package peer

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/remote"
	"github.com/irie-people/irie/internal/testutil/peertest"
)

func TestParseLinkReadsWhatPairLinkWrites(t *testing.T) {
	fp := strings.Repeat("AB", 32)
	l, err := ParseLink(remote.PairLink("https://studio.local:7387", "123456", fp, "Studio"))
	if err != nil {
		t.Fatal(err)
	}
	if l != (Link{URL: "https://studio.local:7387", Code: "123456", Fingerprint: fp, Name: "Studio"}) {
		t.Errorf("link = %+v", l)
	}
	for _, bad := range []string{
		"https://studio.local:7387",
		"irie://pair?u=http://studio.local:7387&c=1&f=" + fp,
		"irie://pair?u=https://studio.local:7387&f=" + fp,
		"irie://pair?u=https://studio.local:7387&c=1&f=abc",
	} {
		if _, err := ParseLink(bad); err == nil {
			t.Errorf("ParseLink(%q) passed", bad)
		}
	}
}

func TestAClientPairsCallsAndFollowsTheOtherMachine(t *testing.T) {
	g := peertest.Start(t)
	rows := []ipc.Session{{ID: "s1", Name: "fix the build", State: ipc.StateWorking}}
	g.Core.Start(rows, nil)
	g.Core.Set(ipc.OpList, ipc.ListResult{Sessions: rows})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	cl, err := New(g.URL, "", g.Fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	info, err := cl.Info(ctx)
	if err != nil || info.Name != "Peer" || info.API != ipc.API {
		t.Fatalf("info = %+v, %v", info, err)
	}
	if _, err := cl.Pair(ctx, "000000", "Mac (Irie)"); err == nil {
		t.Fatal("a wrong code paired")
	}
	token, err := cl.Pair(ctx, g.Code(t), "Mac (Irie)")
	if err != nil || token == "" {
		t.Fatalf("pair: %q, %v", token, err)
	}

	var list ipc.ListResult
	if err := cl.Call(ctx, ipc.OpList, nil, &list); err != nil || len(list.Sessions) != 1 || list.Sessions[0].ID != "s1" {
		t.Fatalf("list = %+v, %v", list, err)
	}
	// The gateway wrote down what this machine's connection agreed, for
	// `irie remote devices` there.
	if ds := g.Devices(t); len(ds) != 1 {
		t.Errorf("the gateway keeps %d machines, want this one", len(ds))
	} else if ds[0].Agreed != "TLS 1.3, X25519MLKEM768" {
		t.Errorf("the gateway keeps this machine's connection as %q", ds[0].Agreed)
	}
	g.Core.Set(ipc.OpSend, ipc.Errorf(ipc.CodeBusy, "it waits for you"))
	var e *ipc.Error
	if err := cl.Call(ctx, ipc.OpSend, ipc.SendArgs{Session: "s1", Text: "hi"}, nil); !errors.As(err, &e) || e.Code != ipc.CodeBusy {
		t.Errorf("send: %v; want the core's own error", err)
	}

	frames, _, err := cl.Subscribe(ctx, ipc.SubscribeArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if f := <-frames; f.T != ipc.FrameSnapshot || len(f.Sessions) != 1 {
		t.Fatalf("first frame = %+v", f)
	}
	g.Core.Send(ipc.Frame{T: ipc.FrameRemove, ID: "s1"})
	if f := <-frames; f.T != ipc.FrameRemove || f.ID != "s1" {
		t.Fatalf("next frame = %+v", f)
	}

	// Unpaired, the token works no more.
	if err := cl.Forget(ctx); err != nil {
		t.Fatal(err)
	}
	if err := cl.Call(ctx, ipc.OpList, nil, &list); !errors.As(err, &e) || e.Code != "unpaired" {
		t.Errorf("list after forget: %v", err)
	}
}

func TestAClientTrustsOnlyTheAuthorityItPinned(t *testing.T) {
	g := peertest.Start(t)
	other := sha256.Sum256([]byte("another authority"))
	cl, err := New(g.URL, "", hex.EncodeToString(other[:]))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := cl.Info(ctx); err == nil || !strings.Contains(err.Error(), "not from the "+brand.Name+" authority") {
		t.Errorf("info under another authority: %v", err)
	}
	if _, err := New("http://127.0.0.1:1", "", g.Fingerprint); err == nil {
		t.Error("a plain-HTTP address passed")
	}
}

func TestPeersAreKeptPrivately(t *testing.T) {
	dir := t.TempDir()
	if ps, err := Load(dir); err != nil || len(ps) != 0 {
		t.Fatalf("no file: %v, %v", ps, err)
	}
	p := Peer{URL: "https://asahi.local:7387", Token: "t", Fingerprint: strings.Repeat("0", 64)}
	if err := Save(dir, "Asahi", p); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, "Studio", p); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(dir, File)); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("peers.json: %v, %v", fi.Mode(), err)
	}
	if err := Remove(dir, "Studio"); err != nil {
		t.Fatal(err)
	}
	ps, err := Load(dir)
	if err != nil || len(ps) != 1 || ps["Asahi"] != p {
		t.Errorf("peers = %+v, %v", ps, err)
	}
	for _, bad := range []string{"", "a/b", "two words", strings.Repeat("x", 31), "^x"} {
		if CheckName(bad) == nil {
			t.Errorf("CheckName(%q) passed", bad)
		}
	}
}

// The link between machines, as a phone's, agrees its keys with the hybrid
// post-quantum X25519MLKEM768, so what it carries today stays sealed once a
// quantum computer can break X25519. A client that offers only X25519, as
// a phone from before iOS 26 does, still gets in.
func TestTheLinkAgreesItsKeysPostQuantum(t *testing.T) {
	ca, err := remote.LoadAuthority(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	leaves := &remote.Leaves{CA: ca, Names: func() []string { return nil }, Addrs: func() []net.IP { return nil }}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{
		Handler:   http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, r.TLS.CurveID.String()) }),
		TLSConfig: remote.AppTLS(leaves),
	}
	go srv.ServeTLS(ln, "", "")
	t.Cleanup(func() { srv.Close() })

	c, err := New("https://"+ln.Addr().String(), "", ca.FingerprintHex())
	if err != nil {
		t.Fatal(err)
	}
	agreed := func(hc *http.Client) (tls.CurveID, string) {
		t.Helper()
		res, err := hc.Get(c.URL + "/")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.TLS.CurveID, string(b)
	}
	if got, server := agreed(c.http); got != tls.X25519MLKEM768 || server != tls.X25519MLKEM768.String() {
		t.Errorf("the link agreed on %v (the gateway saw %s), not the post-quantum X25519MLKEM768", got, server)
	}

	want, _ := hex.DecodeString(ca.FingerprintHex())
	classical := pinnedTLS(want, "127.0.0.1")
	classical.CurvePreferences = []tls.CurveID{tls.X25519}
	if got, _ := agreed(&http.Client{Transport: &http.Transport{TLSClientConfig: classical}}); got != tls.X25519 {
		t.Errorf("a client with X25519 alone agreed on %v", got)
	}
}

// The link is TLS 1.3 and nothing older, from both ends: the gateway turns
// away a client that has only TLS 1.2, and a client refuses a gateway that
// has only TLS 1.2. So a machine's certificate, with its name and
// addresses, never crosses the network in the clear, and no link falls
// back to a version without a post-quantum key exchange. The gateway says
// what each connection agreed, and marks one a quantum computer could
// later undo.
func TestTheLinkIsTLS13AndNothingOlder(t *testing.T) {
	ca, err := remote.LoadAuthority(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	leaves := &remote.Leaves{CA: ca, Names: func() []string { return nil }, Addrs: func() []net.IP { return nil }}
	serve := func(conf *tls.Config) string {
		t.Helper()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		srv := &http.Server{
			Handler:   http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, remote.Agreed(r.TLS)) }),
			TLSConfig: conf,
			ErrorLog:  log.New(io.Discard, "", 0), // the handshakes it refuses are the test's point
		}
		go srv.ServeTLS(ln, "", "")
		t.Cleanup(func() { srv.Close() })
		return "https://" + ln.Addr().String()
	}
	want, _ := hex.DecodeString(ca.FingerprintHex())
	get := func(url string, conf *tls.Config) (string, error) {
		t.Helper()
		res, err := (&http.Client{Transport: &http.Transport{TLSClientConfig: conf}, Timeout: 10 * time.Second}).Get(url + "/")
		if err != nil {
			return "", err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b), nil
	}

	gateway := serve(remote.AppTLS(leaves))
	if agreed, err := get(gateway, pinnedTLS(want, "127.0.0.1")); err != nil || agreed != "TLS 1.3, X25519MLKEM768" {
		t.Errorf("a peer's connection agreed %q, %v", agreed, err)
	}
	classical := pinnedTLS(want, "127.0.0.1")
	classical.CurvePreferences = []tls.CurveID{tls.X25519}
	if agreed, err := get(gateway, classical); err != nil || agreed != "TLS 1.3, X25519 (not post-quantum)" {
		t.Errorf("a connection with X25519 alone agreed %q, %v", agreed, err)
	}
	old := pinnedTLS(want, "127.0.0.1")
	old.MinVersion, old.MaxVersion = tls.VersionTLS12, tls.VersionTLS12
	if agreed, err := get(gateway, old); err == nil {
		t.Errorf("the gateway let a client with only TLS 1.2 in, on %q", agreed)
	}

	stale := remote.AppTLS(leaves)
	stale.MinVersion, stale.MaxVersion = tls.VersionTLS12, tls.VersionTLS12
	if agreed, err := get(serve(stale), pinnedTLS(want, "127.0.0.1")); err == nil {
		t.Errorf("a client took a gateway with only TLS 1.2, on %q", agreed)
	}
}

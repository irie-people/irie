package remote

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// lockedBuffer is a log written from the servers' goroutines and read by
// the test.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// TestOnePortServesTheAppAndItsSetupPage: the phone's one port answers
// plain HTTP with the setup page, which names the app at the same port, and
// TLS with the app; a handshake that fails is in the log, with where it came
// from and why; and the port closes when the gateway stops.
func TestOnePortServesTheAppAndItsSetupPage(t *testing.T) {
	_, srv, _ := gateway(t)
	logs := &lockedBuffer{}
	srv.log = slog.New(slog.NewTextHandler(logs, nil))
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	srv.opt.Listen, srv.opt.Port = "127.0.0.1", port
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Run(ctx) }()
	defer func() {
		cancel()
		<-done
	}()
	at := "127.0.0.1:" + strconv.Itoa(port)
	for i := 0; ; i++ {
		c, err := net.Dial("tcp", at)
		if err == nil {
			c.Close()
			break
		}
		if i == 100 {
			t.Fatalf("the gateway never listened: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Plain HTTP: the setup page, and nothing of the app's.
	res, err := http.Get("http://" + at + "/setup.json")
	if err != nil {
		t.Fatal(err)
	}
	var setup struct{ HTTPS string }
	json.NewDecoder(res.Body).Decode(&setup)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || setup.HTTPS != "https://"+at+"/" {
		t.Errorf("setup.json over HTTP: %s, https %q", res.Status, setup.HTTPS)
	}
	if res, err := http.Get("http://" + at + "/api/info"); err != nil || res.StatusCode != http.StatusNotFound {
		t.Errorf("the API over plain HTTP: %v %v", res, err)
	}

	// TLS: the app, from a certificate of Irie's authority.
	roots := x509.NewCertPool()
	roots.AddCert(srv.ca.Cert)
	phone := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: "localhost"}}}
	res, err = phone.Get("https://" + at + "/api/info")
	if err != nil {
		t.Fatal(err)
	}
	var info Info
	json.NewDecoder(res.Body).Decode(&info)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || info.Name != "Studio" || res.TLS == nil || res.TLS.Version != tls.VersionTLS13 {
		t.Errorf("the app over TLS: %s, %+v", res.Status, info)
	}

	// A client that doesn't trust the authority is turned away, and the log
	// says so once.
	stranger := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{ServerName: "localhost"}}}
	for range 2 {
		if res, err := stranger.Get("https://" + at + "/"); err == nil {
			res.Body.Close()
			t.Fatal("a client that doesn't trust Irie's authority got in")
		}
	}
	for i := 0; !strings.Contains(logs.String(), "handshake failed"); i++ {
		if i == 100 {
			t.Fatalf("no handshake failure in the log:\n%s", logs)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if got := logs.String(); strings.Count(got, "handshake failed") != 1 || !strings.Contains(got, "from=127.0.0.1:") || !strings.Contains(got, "bad certificate") {
		t.Errorf("the log:\n%s", got)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run went on after its context ended")
	}
	done <- nil
	if c, err := net.Dial("tcp", at); err == nil {
		c.Close()
		t.Error("the port is still open")
	}
}

// TestSplitSortsConnectionsByTheirFirstByte: a connection that opens with a
// TLS handshake goes to one side and any other to the other, each with the
// byte that sorted it given back and the address it dialed kept; one that
// says nothing in time is closed; and closing a side closes the port.
func TestSplitSortsConnectionsByTheirFirstByte(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	tlsSide, plainSide := split(ln, 200*time.Millisecond)
	if tlsSide.Addr().String() != ln.Addr().String() || plainSide.Addr().String() != ln.Addr().String() {
		t.Errorf("the sides' address: %v %v, want %v", tlsSide.Addr(), plainSide.Addr(), ln.Addr())
	}
	send := func(first string) net.Conn {
		t.Helper()
		c, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		if _, err := io.WriteString(c, first); err != nil {
			t.Fatal(err)
		}
		return c
	}
	accept := func(l net.Listener, want string) net.Conn {
		t.Helper()
		got := make(chan net.Conn, 1)
		go func() {
			c, err := l.Accept()
			if err != nil {
				t.Error(err)
			}
			got <- c
		}()
		select {
		case c := <-got:
			if c == nil {
				t.FailNow()
			}
			t.Cleanup(func() { c.Close() })
			b := make([]byte, len(want))
			c.SetReadDeadline(time.Now().Add(2 * time.Second))
			if _, err := io.ReadFull(c, b); err != nil || string(b) != want {
				t.Errorf("read %q, %v; want %q", b, err, want)
			}
			if c.LocalAddr().String() != ln.Addr().String() {
				t.Errorf("the address it dialed: %v, want %v", c.LocalAddr(), ln.Addr())
			}
			return c
		case <-time.After(2 * time.Second):
			t.Fatalf("no connection for %q", want)
		}
		return nil
	}
	send("\x16\x03\x01hello")
	accept(tlsSide, "\x16\x03\x01hello")
	client := send("GET / HTTP/1.1\r\n")
	plain := accept(plainSide, "GET / HTTP/1.1\r\n")

	// The HTTP server half-closes a connection as it would its TCP one:
	// the client reads the end, and can still be heard.
	cw, ok := plain.(interface{ CloseWrite() error })
	if !ok || cw.CloseWrite() != nil {
		t.Fatal("a sorted connection can't be half-closed")
	}
	client.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := client.Read(make([]byte, 1)); err != io.EOF {
		t.Errorf("after a half-close the client reads %v, want EOF", err)
	}
	io.WriteString(client, "Host: x\r\n")
	plain.SetReadDeadline(time.Now().Add(2 * time.Second))
	if b := make([]byte, 9); func() bool { _, err := io.ReadFull(plain, b); return err != nil || string(b) != "Host: x\r\n" }() {
		t.Error("the client went unheard after a half-close")
	}

	// Nothing said: closed, and on neither side.
	quiet, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer quiet.Close()
	quiet.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := quiet.Read(make([]byte, 1)); err != io.EOF && !errors.Is(err, net.ErrClosed) && !strings.Contains(err.Error(), "reset") {
		t.Errorf("a connection that said nothing: %v, want it closed", err)
	}

	tlsSide.Close()
	if _, err := plainSide.Accept(); !errors.Is(err, net.ErrClosed) {
		t.Errorf("accept after close: %v", err)
	}
	if c, err := net.Dial("tcp", ln.Addr().String()); err == nil {
		c.Close()
		t.Error("the port is open after its listener closed")
	}
}

// TestAFailedHandshakeIsLoggedOnceAMinuteForEachAddress: a TLS handshake
// that failed is a warning, with where it came from and why, at most once a
// minute for an address, whatever its port; anything else the server says
// stays at debug.
func TestAFailedHandshakeIsLoggedOnceAMinuteForEachAddress(t *testing.T) {
	var out bytes.Buffer
	h := newHandshakeLog(slog.New(slog.NewTextHandler(&out, &slog.HandlerOptions{Level: slog.LevelDebug})))
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return now }
	fail := func(from string) {
		h.Write([]byte("http: TLS handshake error from " + from + ": remote error: tls: unknown certificate authority\n"))
	}
	fail("[fe80::1405:2a4e:dc22:2703%en0]:54210")
	fail("[fe80::1405:2a4e:dc22:2703%en0]:54211")
	fail("10.0.0.7:60001")
	now = now.Add(time.Minute)
	fail("[fe80::1405:2a4e:dc22:2703%en0]:54212")
	h.Write([]byte("http: superfluous response.WriteHeader call\n"))
	got := out.String()
	if n := strings.Count(got, "level=WARN msg=\"handshake failed\""); n != 3 {
		t.Errorf("%d warnings, want 3:\n%s", n, got)
	}
	for _, want := range []string{
		`from=[fe80::1405:2a4e:dc22:2703%en0]:54210 err="remote error: tls: unknown certificate authority"`,
		"from=10.0.0.7:60001",
		"from=[fe80::1405:2a4e:dc22:2703%en0]:54212",
		`level=DEBUG msg="http: superfluous response.WriteHeader call"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in:\n%s", want, got)
		}
	}
	if strings.Contains(got, ":54211") {
		t.Errorf("a second failure within the minute was logged:\n%s", got)
	}
}

// flaky fails its first Accept with an error that passes, as one does when
// the process runs out of file descriptors.
type flaky struct {
	net.Listener
	failed bool
}

func (l *flaky) Accept() (net.Conn, error) {
	if !l.failed {
		l.failed = true
		return nil, passing{}
	}
	return l.Listener.Accept()
}

type passing struct{}

func (passing) Error() string   { return "accept: too many open files" }
func (passing) Timeout() bool   { return false }
func (passing) Temporary() bool { return true }

// TestSplitWaitsOutAnAcceptErrorThatPasses: the port goes on taking
// connections after one, as net/http's Serve does.
func TestSplitWaitsOutAnAcceptErrorThatPasses(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, plainSide := split(&flaky{Listener: ln}, time.Second)
	defer plainSide.Close()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	io.WriteString(c, "GET / HTTP/1.1\r\n")
	got := make(chan error, 1)
	go func() {
		s, err := plainSide.Accept()
		if err == nil {
			s.Close()
		}
		got <- err
	}()
	select {
	case err := <-got:
		if err != nil {
			t.Errorf("accept after an error that passes: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the port stopped taking connections after an error that passes")
	}
}

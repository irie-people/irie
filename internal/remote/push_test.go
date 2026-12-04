package remote

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/ipc"
)

// The example of RFC 8291 §5 and Appendix A.
const (
	rfcPlaintext = "When I grow up, I want to be a watermelon"
	rfcASPrivate = "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"
	rfcUAPrivate = "q1dXpw3UpT5VOmu_cf_v6ih07Aems3njxI-JWgLcM94"
	rfcUAPublic  = "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"
	rfcSalt      = "DGv6ra1nlYgDCS1FRnbzlw"
	rfcAuth      = "BTBZMqHH6r4Tts7J_aSIgg"
	rfcBody      = "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml" +
		"mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT" +
		"pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
)

// dec decodes base64url, or fails the test.
func dec(t *testing.T, s string) []byte {
	t.Helper()
	b, err := unb64(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestEncryptMatchesRFC8291(t *testing.T) {
	asD := dec(t, rfcASPrivate)
	as, err := ecdh.P256().NewPrivateKey(asD)
	if err != nil {
		t.Fatal(err)
	}
	// The RFC's example has no padding.
	got, err := encrypt([]byte(rfcPlaintext), dec(t, rfcUAPublic), dec(t, rfcAuth), as, dec(t, rfcSalt), 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := dec(t, rfcBody); !bytes.Equal(got, want) {
		t.Errorf("encrypt =\n%s\nwant\n%s", b64(got), rfcBody)
	}
}

// decrypt opens a push message as the phone would (RFC 8291 §3.4), and
// takes its padding off: the delimiter is the last byte that is not zero,
// and 2 in a message's one record (RFC 8188 §2, RFC 8291 §4).
func decrypt(t *testing.T, body, uaPrivate, auth []byte) []byte {
	t.Helper()
	plain := unseal(t, body, uaPrivate, auth)
	end := len(plain) - 1
	for end >= 0 && plain[end] == 0 {
		end--
	}
	if end < 0 || plain[end] != 2 {
		t.Fatalf("no last-record delimiter: %q", plain)
	}
	return plain[:end]
}

// unseal is a push message's record as it was sealed: the message, the
// delimiter and the padding.
func unseal(t *testing.T, body, uaPrivate, auth []byte) []byte {
	t.Helper()
	ua, err := ecdh.P256().NewPrivateKey(uaPrivate)
	if err != nil {
		t.Fatal(err)
	}
	salt, rs, idlen := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	if rs != recordSize || idlen != 65 {
		t.Fatalf("header: rs %d, idlen %d", rs, idlen)
	}
	asPub, err := ecdh.P256().NewPublicKey(body[21 : 21+idlen])
	if err != nil {
		t.Fatal(err)
	}
	secret, err := ua.ECDH(asPub)
	if err != nil {
		t.Fatal(err)
	}
	hm := func(key []byte, parts ...[]byte) []byte {
		m := hmac.New(sha256.New, key)
		for _, p := range parts {
			m.Write(p)
		}
		return m.Sum(nil)
	}
	ikm := hm(hm(auth, secret), []byte("WebPush: info\x00"), ua.PublicKey().Bytes(), asPub.Bytes(), []byte{1})
	prk := hm(salt, ikm)
	block, _ := aes.NewCipher(hm(prk, []byte("Content-Encoding: aes128gcm\x00\x01"))[:16])
	gcm, _ := cipher.NewGCM(block)
	plain, err := gcm.Open(nil, hm(prk, []byte("Content-Encoding: nonce\x00\x01"))[:12], body[21+idlen:], nil)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

// TestEveryPushIsOneLength: a push service can't read a notification, but
// it sees how long each is, and that follows the session's name and what it
// asks. So each goes out at one length, pushSize: the message, the
// delimiter, then zeros. The phone reads the same words whatever their
// length.
func TestEveryPushIsOneLength(t *testing.T) {
	as, err := ecdh.P256().NewPrivateKey(dec(t, rfcASPrivate))
	if err != nil {
		t.Fatal(err)
	}
	seal := func(plain []byte, size int) ([]byte, error) {
		return encrypt(plain, dec(t, rfcUAPublic), dec(t, rfcAuth), as, dec(t, rfcSalt), size)
	}
	// The longest message that goes out at that length.
	const room = pushSize - headerSize - 16 - 1
	for _, n := range []int{0, 1, len(rfcPlaintext), 500, room - 1, room} {
		plain := bytes.Repeat([]byte("a"), n)
		body, err := seal(plain, pushSize)
		if err != nil {
			t.Fatalf("%d bytes: %v", n, err)
		}
		if len(body) != pushSize {
			t.Errorf("%d bytes went out as %d; every push is %d", n, len(body), pushSize)
		}
		rec := unseal(t, body, dec(t, rfcUAPrivate), dec(t, rfcAuth))
		if len(rec) != room+1 || !bytes.Equal(rec[:n], plain) || rec[n] != 2 || bytes.Count(rec[n+1:], []byte{0}) != len(rec)-n-1 {
			t.Errorf("%d bytes: the record is %d bytes, and not the message, a 2 and zeros", n, len(rec))
		}
		if got := decrypt(t, body, dec(t, rfcUAPrivate), dec(t, rfcAuth)); !bytes.Equal(got, plain) {
			t.Errorf("%d bytes: the phone read %d", n, len(got))
		}
	}
	// A longer message goes as it is: padding never cuts one.
	long := bytes.Repeat([]byte("a"), room+1)
	body, err := seal(long, pushSize)
	if err != nil || len(body) != pushSize+1 {
		t.Fatalf("%d bytes padded to %d: %d bytes, %v", len(long), pushSize, len(body), err)
	}
	if got := decrypt(t, body, dec(t, rfcUAPrivate), dec(t, rfcAuth)); !bytes.Equal(got, long) {
		t.Errorf("%d bytes padded to %d: the phone read %d", len(long), pushSize, len(got))
	}
	// Up to the longest a record holds (RFC 8291 §4), which fills it. A
	// byte more leaves no room for the delimiter.
	const longest = 3993
	if body, err := seal(bytes.Repeat([]byte("a"), longest), pushSize); err != nil || len(body) != recordSize {
		t.Errorf("the longest message a record holds: %d bytes, %v", len(body), err)
	}
	if _, err := seal(bytes.Repeat([]byte("a"), longest+1), pushSize); err == nil {
		t.Error("a message too long for one record was sealed")
	}
}

// TestNoNotificationIsLongerThanItsPadding: one length hides how long a
// notification is only while none is longer. The gateway bounds what it
// writes, so the longest it can write still fits: a name, a question and a
// machine's name of nothing but the characters that take the most room in
// JSON, six bytes each.
func TestNoNotificationIsLongerThanItsPadding(t *testing.T) {
	const room = pushSize - headerSize - 16 - 1
	id := "s" + strings.Repeat("z", 12) // as long as a session's id
	for _, worst := range []string{"<", " ", "\x01", "😀", "\xff"} {
		long := strings.Repeat(worst, 1000)
		for _, state := range []string{ipc.StateNeedsYou, ipc.StateFailed, ipc.StateStalled, ipc.StateDone} {
			n, _, _, ok := news(&seen{name: long, state: "working"}, seen{name: long, state: state, detail: long}, long)
			if !ok {
				t.Fatalf("%s is no news", state)
			}
			n.Tag = "m00000000:" + id
			n.URL = "#/m/m00000000/s/" + id
			payload, err := json.Marshal(n)
			if err != nil {
				t.Fatal(err)
			}
			if len(payload) > room {
				t.Errorf("a notification of %q, %s: %d bytes, and a push holds %d before it grows", worst, state, len(payload), room)
			}
		}
	}
}

// TestAPushTooLargeForItsServiceGoesAgainWithoutPadding: every push
// service a browser has takes a body of pushSize, but padding must never
// cost a notification. One that refuses a message as too large gets it
// again as it is, and when it takes that, its messages go that way for a
// day and the log says so; then the padding is tried on it again. A service
// that refuses the message as it is too was not refusing the padding, and
// keeps it.
func TestAPushTooLargeForItsServiceGoesAgainWithoutPadding(t *testing.T) {
	var limit atomic.Int64 // the longest body the push service takes
	sizes := make(chan int, 8)
	bodies := make(chan []byte, 8)
	service := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		sizes <- len(b)
		if int64(len(b)) > limit.Load() {
			http.Error(w, `{"reason":"PayloadTooLarge"}`, http.StatusRequestEntityTooLarge)
			return
		}
		bodies <- b
		w.WriteHeader(http.StatusCreated)
	}))
	defer service.Close()
	var logged bytes.Buffer
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	ps := newPusher(slog.New(slog.NewTextHandler(&logged, nil)))
	ps.client = service.Client()
	ps.now = func() time.Time { return now }
	vapid, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	vpub, _ := vapid.PublicKey.Bytes()
	vpriv := make([]byte, 32)
	vapid.D.FillBytes(vpriv)
	p := Push{Endpoint: service.URL + "/push/abc", P256dh: rfcUAPublic, Auth: rfcAuth, VAPIDPublic: b64(vpub), VAPIDPrivate: b64(vpriv)}
	note := Note{Title: "parser needs you", Body: "Asks: may it run rm -rf build? · Studio", Tag: "s1", URL: "/s/s1"}
	payload, _ := json.Marshal(note)
	bare := headerSize + len(payload) + 1 + 16
	// sent is how long each body the service was sent was, in order.
	sent := func() []int {
		var ns []int
		for {
			select {
			case n := <-sizes:
				ns = append(ns, n)
			default:
				return ns
			}
		}
	}
	// read is the notification the phone got.
	read := func() Note {
		t.Helper()
		var n Note
		select {
		case b := <-bodies:
			if err := json.Unmarshal(decrypt(t, b, dec(t, rfcUAPrivate), dec(t, rfcAuth)), &n); err != nil {
				t.Fatal(err)
			}
		default:
			t.Fatal("the push service took no message")
		}
		return n
	}
	// less is how often the log has said a service's messages are padded less.
	less := func() int { return strings.Count(logged.String(), "padded less for a day") }
	ctx := context.Background()

	// A service that takes what every browser's does gets the padded
	// message, in one request.
	limit.Store(pushSize)
	if err := ps.send(ctx, p, note, true); err != nil {
		t.Fatal(err)
	}
	if got := sent(); !slices.Equal(got, []int{pushSize}) || read() != note || logged.Len() != 0 {
		t.Errorf("to a service that takes the padded message: bodies of %v, log %q", got, logged.String())
	}

	// One that refuses everything as too large has not refused the
	// padding: the notification fails, and the next is padded as before.
	limit.Store(10)
	var se *serviceError
	if err := ps.send(ctx, p, note, true); !errors.As(err, &se) || se.code != http.StatusRequestEntityTooLarge || !strings.Contains(se.body, "PayloadTooLarge") {
		t.Errorf("to a service that takes nothing: %v", err)
	}
	if got := sent(); !slices.Equal(got, []int{pushSize, bare}) || less() != 0 {
		t.Errorf("to a service that takes nothing: bodies of %v, want %v; log:\n%s", got, []int{pushSize, bare}, logged.String())
	}
	limit.Store(pushSize)
	if err := ps.send(ctx, p, note, true); err != nil {
		t.Fatal(err)
	}
	if got := sent(); !slices.Equal(got, []int{pushSize}) || read() != note {
		t.Errorf("after a service refused everything: bodies of %v, want one of %d", got, pushSize)
	}

	// One that takes less than the padded message gets it again as it is,
	// and the next message starts there.
	limit.Store(1000)
	if err := ps.send(ctx, p, note, true); err != nil {
		t.Fatal(err)
	}
	if got := sent(); !slices.Equal(got, []int{pushSize, bare}) || read() != note {
		t.Errorf("to a service that takes 1000 bytes: bodies of %v, want %v", got, []int{pushSize, bare})
	}
	if l := logged.String(); less() != 1 || !strings.Contains(l, "service="+service.URL) || !strings.Contains(l, "refused=2560 took=0") || !strings.Contains(l, "until=2026-12-04T12:00:00Z") {
		t.Errorf("the log after one refusal:\n%s", l)
	}
	now = now.Add(lessFor - time.Second)
	if err := ps.send(ctx, p, note, false); err != nil {
		t.Fatal(err)
	}
	if got := sent(); !slices.Equal(got, []int{bare}) || read() != note || less() != 1 {
		t.Errorf("the next message, within the day: bodies of %v, log:\n%s", got, logged.String())
	}

	// A day on, the padding is tried again. A service that still refuses
	// it is in the log again; one that now takes it has its padding back.
	now = now.Add(time.Second)
	if err := ps.send(ctx, p, note, true); err != nil {
		t.Fatal(err)
	}
	if got := sent(); !slices.Equal(got, []int{pushSize, bare}) || read() != note || less() != 2 {
		t.Errorf("a day on, to a service that still takes 1000 bytes: bodies of %v, log:\n%s", got, logged.String())
	}
	now = now.Add(lessFor)
	limit.Store(pushSize)
	for range 2 {
		if err := ps.send(ctx, p, note, true); err != nil {
			t.Fatal(err)
		}
		if got := sent(); !slices.Equal(got, []int{pushSize}) || read() != note || less() != 2 {
			t.Errorf("a day on, to a service that takes the padded message again: bodies of %v, log:\n%s", got, logged.String())
		}
	}
}

func TestVAPIDTokenIsSignedByThePhonesKey(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	exp := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	jwt, err := vapidToken("https://web.push.apple.com", k, exp)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt %q", jwt)
	}
	var claims map[string]any
	json.Unmarshal(dec(t, parts[1]), &claims)
	if claims["aud"] != "https://web.push.apple.com" || claims["sub"] != vapidSubject || int64(claims["exp"].(float64)) != exp.Unix() {
		t.Errorf("claims %v", claims)
	}
	sig := dec(t, parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if len(sig) != 64 || !ecdsa.Verify(&k.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Error("the signature does not verify")
	}
}

func TestNewsIsWhatAPersonWouldWantToHear(t *testing.T) {
	working := seen{name: "parser", state: ipc.StateWorking, detail: "Running the tests"}
	asks := seen{name: "parser", state: ipc.StateNeedsYou, detail: "Asks: may it run rm -rf build?"}
	asksMore := seen{name: "parser", state: ipc.StateNeedsYou, detail: "Asks: may it push?"}
	done := seen{name: "parser", state: ipc.StateDone}
	for _, tc := range []struct {
		name         string
		was          *seen
		now          seen
		title        string
		urgent, done bool
	}{
		{"it needs you", &working, asks, "parser needs you", true, false},
		{"it asks something else", &asks, asksMore, "parser needs you", true, false},
		{"it asks the same again", &asks, asks, "", false, false},
		{"its turn ended", &working, done, "parser is done", false, true},
		{"it failed", &working, seen{name: "parser", state: ipc.StateFailed}, "parser failed", true, false},
		{"a new session at work", nil, working, "", false, false},
		{"a new session that needs you", nil, asks, "parser needs you", true, false},
		{"still done", &done, done, "", false, false},
	} {
		n, urgent, isDone, ok := news(tc.was, tc.now, "Studio")
		if ok != (tc.title != "") || n.Title != tc.title || urgent != tc.urgent || isDone != tc.done {
			t.Errorf("%s: %+v urgent %v done %v ok %v", tc.name, n, urgent, isDone, ok)
		}
		if ok && !strings.HasSuffix(n.Body, " · Studio") {
			t.Errorf("%s: body %q", tc.name, n.Body)
		}
	}
}

func TestAPhoneHearsWhenASessionNeedsIt(t *testing.T) {
	// The push service: it takes what a phone would get.
	got := make(chan *http.Request, 8)
	bodies := make(chan []byte, 8)
	service := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- r
		bodies <- b
		w.WriteHeader(http.StatusCreated)
	}))
	defer service.Close()

	ts, srv, f := gateway(t)
	srv.pusher.client = service.Client()
	allowEndpoint = func(*url.URL) bool { return true } // the test's own push service
	defer func() { allowEndpoint = pushService }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go srv.notify(ctx) // as Run does
	code, _ := srv.store.NewCode(CodeLife)
	_, out := post(t, ts.URL+"/api/pair", "", `{"code":"`+code+`"}`)
	token := out["token"].(string)

	// The phone's key for the subscription, which it makes itself.
	vapid, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	vpub, _ := vapid.PublicKey.Bytes()
	vpriv := make([]byte, 32)
	vapid.D.FillBytes(vpriv)
	sub := map[string]any{
		"subscription": map[string]any{"endpoint": service.URL + "/push/abc", "keys": map[string]string{"p256dh": rfcUAPublic, "auth": rfcAuth}},
		"vapid":        map[string]string{"public": b64(vpub), "private": b64(vpriv)},
		"done":         false,
	}
	body, _ := json.Marshal(sub)
	req, _ := http.NewRequest("POST", ts.URL+"/api/push", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("push on: %v %v", res, err)
	}

	open := func() (Note, *http.Request) {
		t.Helper()
		select {
		case r := <-got:
			var n Note
			b := <-bodies
			if len(b) != pushSize {
				t.Errorf("a push of %d bytes; every one is %d, whatever it says", len(b), pushSize)
			}
			if err := json.Unmarshal(decrypt(t, b, dec(t, rfcUAPrivate), dec(t, rfcAuth)), &n); err != nil {
				t.Fatal(err)
			}
			return n, r
		case <-time.After(5 * time.Second):
			t.Fatal("no notification came")
		}
		return Note{}, nil
	}
	hello, r := open()
	if !strings.Contains(hello.Title, "Studio") || r.Header.Get("Content-Encoding") != "aes128gcm" || r.Header.Get("TTL") == "" ||
		!strings.HasPrefix(r.Header.Get("Authorization"), "vapid t=") || !strings.HasSuffix(r.Header.Get("Authorization"), ", k="+b64(vpub)) ||
		len(r.Header.Get("Topic")) != 32 {
		t.Errorf("first notification %+v, headers %v", hello, r.Header)
	}

	// The same subscription again, asking for finished turns too, gets no
	// first notification again.
	sub["done"] = true
	body, _ = json.Marshal(sub)
	req, _ = http.NewRequest("POST", ts.URL+"/api/push", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("push again: %v %v", res, err)
	}
	select {
	case <-got:
		t.Error("a subscription sent again got a first notification again")
	case <-time.After(300 * time.Millisecond):
	}
	if ds, _ := srv.store.Devices(); len(ds) != 1 || ds[0].Push == nil || !ds[0].Push.Done {
		t.Errorf("devices after asking for finished turns: %+v", ds)
	}
	sub["done"] = false
	body, _ = json.Marshal(sub)
	req, _ = http.NewRequest("POST", ts.URL+"/api/push", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("push without finished turns: %v %v", res, err)
	}

	// The core's sessions: at work at first, which is not news; then one
	// needs you, which is; then its turn ends, which this phone did not
	// ask for.
	f.frames <- ipc.Frame{T: ipc.FrameSnapshot, Sessions: []ipc.Session{{ID: "s1", Name: "parser", State: ipc.StateWorking}}}
	f.frames <- ipc.Frame{T: ipc.FrameUpsert, Session: &ipc.Session{ID: "s1", Name: "parser", State: ipc.StateNeedsYou, Detail: "Asks: may it run rm -rf build?"}}
	n, r := open()
	if n.Title != "parser needs you" || n.Body != "Asks: may it run rm -rf build? · Studio" || !strings.HasSuffix(n.URL, "/s/s1") || r.Header.Get("Urgency") != "high" {
		t.Errorf("needs you: %+v, urgency %q", n, r.Header.Get("Urgency"))
	}
	f.frames <- ipc.Frame{T: ipc.FrameUpsert, Session: &ipc.Session{ID: "s1", Name: "parser", State: ipc.StateDone}}
	select {
	case <-got:
		t.Error("a finished turn was pushed to a phone that did not ask for it")
	case <-time.After(300 * time.Millisecond):
	}

	// The phone turns them off.
	req, _ = http.NewRequest("DELETE", ts.URL+"/api/push", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	if res, err := http.DefaultClient.Do(req); err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("push off: %v %v", res, err)
	}
	if ds, _ := srv.store.Devices(); len(ds) != 1 || ds[0].Push != nil {
		t.Errorf("devices after push off: %+v", ds)
	}
}

func TestABadSubscriptionIsRefused(t *testing.T) {
	ts, srv, _ := gateway(t)
	code, _ := srv.store.NewCode(CodeLife)
	_, out := post(t, ts.URL+"/api/pair", "", `{"code":"`+code+`"}`)
	token := out["token"].(string)
	vapid, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	other, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	vpub, _ := other.PublicKey.Bytes() // not vapid's
	vpriv := make([]byte, 32)
	vapid.D.FillBytes(vpriv)
	for _, sub := range []string{
		`{"subscription":{"endpoint":"https://127.0.0.1:8443/router-admin","keys":{"p256dh":"` + rfcUAPublic + `","auth":"` + rfcAuth + `"}}}`,
		`{"subscription":{"endpoint":"https://web.push.apple.com:8443/x","keys":{"p256dh":"` + rfcUAPublic + `","auth":"` + rfcAuth + `"}}}`,
		`{"subscription":{"endpoint":"http://push.example.com/x","keys":{"p256dh":"` + rfcUAPublic + `","auth":"` + rfcAuth + `"}}}`,
		`{"subscription":{"endpoint":"https://web.push.apple.com/x","keys":{"p256dh":"AAAA","auth":"` + rfcAuth + `"}}}`,
		`{"subscription":{"endpoint":"https://web.push.apple.com/x","keys":{"p256dh":"` + rfcUAPublic + `","auth":"` + rfcAuth + `"}},"vapid":{"public":"` + b64(vpub) + `","private":"` + b64(vpriv) + `"}}`,
	} {
		res, out := post(t, ts.URL+"/api/push", token, sub)
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: %s %v", sub, res.Status, out)
		}
	}
}

package remote

import (
	"crypto/tls"
	"os"
	"runtime"
	"testing"
	"time"
)

// TestAgreedSaysWhatAConnectionSettledOn: the version and the key exchange,
// with a key exchange a quantum computer could later undo marked as one,
// and the same for a device's connections that differ only in protocol.
func TestAgreedSaysWhatAConnectionSettledOn(t *testing.T) {
	for _, c := range []struct {
		cs   *tls.ConnectionState
		want string
	}{
		{&tls.ConnectionState{Version: tls.VersionTLS13, CurveID: tls.X25519MLKEM768, NegotiatedProtocol: "h2"}, "TLS 1.3, X25519MLKEM768"},
		{&tls.ConnectionState{Version: tls.VersionTLS13, CurveID: tls.X25519MLKEM768}, "TLS 1.3, X25519MLKEM768"},
		{&tls.ConnectionState{Version: tls.VersionTLS13, CurveID: tls.SecP256r1MLKEM768}, "TLS 1.3, SecP256r1MLKEM768"},
		{&tls.ConnectionState{Version: tls.VersionTLS13, CurveID: tls.X25519, NegotiatedProtocol: "http/1.1"}, "TLS 1.3, X25519 (not post-quantum)"},
		{&tls.ConnectionState{Version: tls.VersionTLS12, CurveID: tls.CurveP256}, "TLS 1.2, CurveP256 (not post-quantum)"},
		{nil, ""},
	} {
		if got := Agreed(c.cs); got != c.want {
			t.Errorf("Agreed(%+v) = %q, want %q", c.cs, got, c.want)
		}
	}
}

// TestWhatADevicesConnectionAgreedIsWrittenDownWhenItChanges: the first a
// phone's connection is known to have agreed is kept at once and said to
// be news, for the log; the same again is neither. A key exchange that is
// not post-quantum after one that was is kept at once, so the list never
// says a link is safer than its last connection was. Any other change is
// kept too, though not within a minute of the last, so a phone going back
// and forth can't keep the file busy; and a request that says nothing
// leaves what is kept.
func TestWhatADevicesConnectionAgreedIsWrittenDownWhenItChanges(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	s := &Store{Dir: t.TempDir(), Now: func() time.Time { return now }}
	code, err := s.NewCode(CodeLife)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := s.Pair(code, "iPhone")
	if err != nil {
		t.Fatal(err)
	}
	// device is the phone as a request finds it, by its token.
	device := func() Device {
		t.Helper()
		d, err := s.Device(token)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	const (
		pq        = "TLS 1.3, X25519MLKEM768"
		classical = "TLS 1.3, X25519 (not post-quantum)"
		another   = "TLS 1.3, CurveP256 (not post-quantum)"
	)

	now = now.Add(time.Second)
	if !s.Saw(device(), pq) {
		t.Fatal("the first a connection agreed was not news")
	}
	if d := device(); d.Agreed != pq || !d.Seen.Equal(now) {
		t.Fatalf("kept %q, seen %v; want %q at %v", d.Agreed, d.Seen, pq, now)
	}
	now = now.Add(time.Second)
	if s.Saw(device(), pq) {
		t.Error("the same again was news")
	}
	// Within the minute, only the change to a key exchange that is not
	// post-quantum is kept: not the way back, nor another of its kind.
	if !s.Saw(device(), classical) {
		t.Error("a key exchange that is not post-quantum, after one that was, was not news at once")
	}
	if d := device(); d.Agreed != classical || !d.Seen.Equal(now) {
		t.Errorf("kept %q, seen %v; want %q at %v", d.Agreed, d.Seen, classical, now)
	}
	now = now.Add(time.Second)
	if s.Saw(device(), pq) {
		t.Error("the way back within a minute of the last change was written down")
	}
	if s.Saw(device(), another) {
		t.Error("another key exchange that is not post-quantum was written down within the minute")
	}
	if s.Saw(device(), classical) {
		t.Error("the same again was news")
	}
	if d := device(); d.Agreed != classical {
		t.Errorf("kept %q within the minute, want %q still", d.Agreed, classical)
	}
	now = now.Add(agreedEvery)
	if !s.Saw(device(), another) {
		t.Error("a change after a minute was not news")
	}
	if d := device(); d.Agreed != another || !d.Seen.Equal(now) {
		t.Errorf("kept %q, seen %v; want %q at %v", d.Agreed, d.Seen, another, now)
	}
	now = now.Add(agreedEvery)
	if !s.Saw(device(), pq) {
		t.Error("the way back after a minute was not news")
	}
	if d := device(); d.Agreed != pq {
		t.Errorf("kept %q, want %q", d.Agreed, pq)
	}
	// A request without TLS, as a test's, says nothing of what it agreed.
	now = now.Add(seenEvery)
	if s.Saw(device(), "") {
		t.Error("a request that agreed nothing was news")
	}
	if d := device(); d.Agreed != pq || !d.Seen.Equal(now) {
		t.Errorf("kept %q, seen %v; want %q still, seen at %v", d.Agreed, d.Seen, pq, now)
	}

	// Only what was written down is news, so the log never says more than
	// the list of phones shows: not while the file can't be written, and
	// not for a phone forgotten since its request came in.
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		if err := os.Chmod(s.Dir, 0o500); err != nil {
			t.Fatal(err)
		}
		now = now.Add(agreedEvery)
		news := s.Saw(device(), classical)
		if err := os.Chmod(s.Dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if d := device(); news || d.Agreed != pq {
			t.Errorf("with a file that can't be written: news %v, kept %q; want no news and %q still", news, d.Agreed, pq)
		}
	}
	was := device()
	if _, err := s.Forget("all"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(agreedEvery)
	if s.Saw(was, classical) {
		t.Error("what a forgotten phone's connection agreed was news")
	}
}

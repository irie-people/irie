package peer

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestSSHToAPeerPutsItsPostQuantumKeyExchangesFirst: where ssh would offer
// a host a classical key exchange ahead of a hybrid, the option is the same
// list with its hybrids moved to the front, each kind in the order it had.
// Nothing joins the list and nothing leaves it: a host held to a few key
// exchanges is held to them still, one allowed an old one keeps it, and a
// list with no hybrid, or with its hybrids first already, gets no option.
func TestSSHToAPeerPutsItsPostQuantumKeyExchangesFirst(t *testing.T) {
	for _, c := range []struct{ name, offered, want string }{
		{"a Mac, whose system config puts P-256 first",
			"ecdh-sha2-nistp256,mlkem768x25519-sha256,sntrup761x25519-sha512,sntrup761x25519-sha512@openssh.com,curve25519-sha256,diffie-hellman-group14-sha256",
			"mlkem768x25519-sha256,sntrup761x25519-sha512,sntrup761x25519-sha512@openssh.com,ecdh-sha2-nistp256,curve25519-sha256,diffie-hellman-group14-sha256"},
		{"OpenSSH 9.6 on a Mac",
			"ecdh-sha2-nistp256,sntrup761x25519-sha512@openssh.com,curve25519-sha256,curve25519-sha256@libssh.org",
			"sntrup761x25519-sha512@openssh.com,ecdh-sha2-nistp256,curve25519-sha256,curve25519-sha256@libssh.org"},
		{"a host the config allows an old key exchange",
			"ecdh-sha2-nistp256,mlkem768x25519-sha256,curve25519-sha256,diffie-hellman-group1-sha1",
			"mlkem768x25519-sha256,ecdh-sha2-nistp256,curve25519-sha256,diffie-hellman-group1-sha1"},
		{"the user's own order, a classical one between two hybrids",
			"sntrup761x25519-sha512,curve25519-sha256,mlkem768nistp256-sha256",
			"sntrup761x25519-sha512,mlkem768nistp256-sha256,curve25519-sha256"},
		{"OpenSSH 10 as it comes: the hybrids are first", "mlkem768x25519-sha256,sntrup761x25519-sha512,sntrup761x25519-sha512@openssh.com,curve25519-sha256,ecdh-sha2-nistp256", ""},
		{"a host held to one hybrid", "mlkem768x25519-sha256", ""},
		{"a host held to classical ones", "ecdh-sha2-nistp256,ecdh-sha2-nistp384", ""},
		{"OpenSSH 8.4, which has none", "ecdh-sha2-nistp256,curve25519-sha256,sntrup4591761x25519-sha512@tinyssh.org", ""},
		{"names that only look like one", "curve25519-sha256,mlkem768x25519-sha256-next,xmlkem768x25519-sha256", ""},
	} {
		offered := strings.Split(c.offered, ",")
		got := hybridsFirst(offered)
		want := c.want
		if want != "" {
			want = "KexAlgorithms=" + want
		}
		if got != want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, want)
		}
		if got == "" {
			continue
		}
		list := strings.Split(strings.TrimPrefix(got, "KexAlgorithms="), ",")
		slices.Sort(list)
		slices.Sort(offered)
		if !slices.Equal(list, offered) {
			t.Errorf("%s: the option names %q, and ssh offered %q: none may join or leave", c.name, list, offered)
		}
	}
	if got := hybridsFirst(nil); got != "" {
		t.Errorf("no key exchanges: %q", got)
	}
}

// TestOnlyNamesAreReadFromSSH: what goes on ssh's command line comes from
// what ssh printed, so only its kexalgorithms line is read, and only names.
func TestOnlyNamesAreReadFromSSH(t *testing.T) {
	got, err := offered("host asahi\nuser alice\nKexAlgorithms ecdh-sha2-nistp256,sntrup761x25519-sha512@openssh.com\nciphers aes256-gcm@openssh.com\n")
	if err != nil || !slices.Equal(got, []string{"ecdh-sha2-nistp256", "sntrup761x25519-sha512@openssh.com"}) {
		t.Errorf("offered = %q, %v", got, err)
	}
	for _, bad := range []string{
		"",
		"host asahi\nciphers aes256-gcm@openssh.com\n",
		"kexalgorithms\n",
		"kexalgorithms curve25519-sha256,,mlkem768x25519-sha256\n",
		"kexalgorithms curve25519-sha256 -oProxyCommand=id\n",
		"kexalgorithms curve25519-sha256,$(id)\n",
		"kexalgorithms curve25519-sha256;id\n",
		"kexalgorithms 'curve25519-sha256'\n",
	} {
		if got, err := offered(bad); err == nil {
			t.Errorf("offered(%q) = %q, want an error", bad, got)
		}
	}
}

// fakeSSH puts a stand-in ssh first on PATH, which answers `ssh -G -- HOST`
// with the script's words, having $host, and writes each question to a
// file; it returns the stand-in's path and what it was asked so far. What
// ssh said before is forgotten, before and after.
func fakeSSH(t *testing.T, script string) (prog string, asked func() []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in ssh is a shell script")
	}
	forget := func() {
		// A question still out would answer into the next test.
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			sshAnswers.Lock()
			n := len(sshAnswers.asking)
			if n == 0 {
				clear(sshAnswers.known)
			}
			sshAnswers.Unlock()
			if n == 0 || time.Now().After(end) {
				return
			}
		}
	}
	forget()
	t.Cleanup(func() {
		forget()
		sshNow = time.Now
	})
	bin := t.TempDir()
	log := filepath.Join(bin, "asked")
	body := "#!/bin/sh\necho \"$*\" >> '" + log + "'\n[ \"$1\" = -G ] && [ \"$2\" = -- ] || exit 64\nhost=$3\n" + script
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return filepath.Join(bin, "ssh"), func() []string {
		data, _ := os.ReadFile(log)
		return strings.Fields(strings.ReplaceAll(strings.TrimSpace(string(data)), " ", "_"))
	}
}

// TestSSHAsksWhatSSHWouldOfferThatHost: the words come from what the
// machine's own ssh says it would offer that host, so each host has its
// own, with that ssh's full path, since the one that was asked is the one
// that must run wherever PATH differs. ssh is asked once a minute for a
// host at most, a change to its config is followed then, and a caller that
// changes its copy changes no one else's.
func TestSSHAsksWhatSSHWouldOfferThatHost(t *testing.T) {
	conf := filepath.Join(t.TempDir(), "kex")
	if err := os.WriteFile(conf, []byte("ecdh-sha2-nistp256,mlkem768x25519-sha256,curve25519-sha256"), 0o644); err != nil {
		t.Fatal(err)
	}
	prog, asked := fakeSSH(t, `echo "hostname $host"
case $host in
strict) echo "kexalgorithms ecdh-sha2-nistp256" ;;
*) echo "kexalgorithms $(cat '`+conf+`')" ;;
esac
`)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	sshNow = func() time.Time { return now }

	want := []string{"-o", "KexAlgorithms=mlkem768x25519-sha256,ecdh-sha2-nistp256,curve25519-sha256"}
	got, opts, err := SSH("asahi")
	if err != nil || got != prog || !slices.Equal(opts, want) {
		t.Fatalf("SSH(asahi) = %q %q, %v; want %q %q", got, opts, err, prog, want)
	}
	// A host the config holds to classical key exchanges is left to them,
	// and to the user's own ssh.
	if got, opts, err := SSH("strict"); err != nil || got != "ssh" || opts != nil {
		t.Errorf("SSH(strict) = %q %q, %v; want plain ssh", got, opts, err)
	}
	opts[1] = "KexAlgorithms=ecdh-sha2-nistp256"
	now = now.Add(sshFresh - time.Second)
	if got, again, err := SSH("asahi"); err != nil || got != prog || !slices.Equal(again, want) {
		t.Errorf("SSH(asahi) after a caller changed its copy = %q %q, %v; want %q %q", got, again, err, prog, want)
	}
	if got, again, err := SSHAsked("asahi"); err != nil || got != prog || !slices.Equal(again, want) {
		t.Errorf("SSHAsked(asahi) = %q %q, %v; want %q %q", got, again, err, prog, want)
	}
	if got, want := asked(), []string{"-G_--_asahi", "-G_--_strict"}; !slices.Equal(got, want) {
		t.Errorf("ssh was asked %q, want %q", got, want)
	}

	// A minute on, ssh is asked again, and says what its config now has.
	if err := os.WriteFile(conf, []byte("mlkem768x25519-sha256,curve25519-sha256"), 0o644); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Second)
	if got, opts, err := SSH("asahi"); err != nil || got != "ssh" || opts != nil {
		t.Errorf("SSH(asahi) a minute on, its hybrid first by itself = %q %q, %v; want plain ssh", got, opts, err)
	}
	if got := asked(); len(got) != 3 || got[2] != "-G_--_asahi" {
		t.Errorf("ssh was asked %q, want asahi a second time", got)
	}
}

// TestAnSSHThatDoesNotSayIsAskedAgain: when ssh can't say what it would
// offer, the link still runs, as plain ssh, and the caller hears why, for
// the log. That answer is not kept: ssh is asked again within seconds,
// where one kept for good would leave every later link without its hybrid.
func TestAnSSHThatDoesNotSayIsAskedAgain(t *testing.T) {
	mark := filepath.Join(t.TempDir(), "up")
	prog, asked := fakeSSH(t, `case $host in
odd) echo "kexalgorithms curve25519-sha256,mlkem768x25519-sha256;id"; exit 0 ;;
esac
[ -e '`+mark+`' ] || { echo "Bad configuration option: nonsense" >&2; echo "terminating, 1 bad configuration options" >&2; exit 255; }
echo "kexalgorithms curve25519-sha256,mlkem768x25519-sha256"
`)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	sshNow = func() time.Time { return now }

	got, opts, err := SSH("asahi")
	if err == nil || got != "ssh" || opts != nil || !strings.Contains(err.Error(), "terminating, 1 bad configuration options") {
		t.Fatalf("SSH while ssh fails = %q %q, %v; want plain ssh and ssh's last words", got, opts, err)
	}
	if err := os.WriteFile(mark, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	now = now.Add(sshRetry - time.Second)
	if _, _, err := SSH("asahi"); err == nil || len(asked()) != 1 {
		t.Errorf("SSH within seconds of a failure: %v, asked %q; want the same failure, and ssh left alone", err, asked())
	}
	now = now.Add(time.Second)
	want := []string{"-o", "KexAlgorithms=mlkem768x25519-sha256,curve25519-sha256"}
	if got, opts, err := SSH("asahi"); err != nil || got != prog || !slices.Equal(opts, want) {
		t.Errorf("SSH once ssh answers = %q %q, %v; want %q %q", got, opts, err, prog, want)
	}
	// An answer that is not a list of names is not put on a command line.
	if got, opts, err := SSH("odd"); err == nil || got != "ssh" || opts != nil {
		t.Errorf("SSH for an answer with more than names in it = %q %q, %v; want plain ssh and an error", got, opts, err)
	}
}

// TestSSHAskedNeverWaits: a caller that holds a lock gets what is known at
// once, or hears that ssh is being asked, and finds the answer when it
// comes back.
func TestSSHAskedNeverWaits(t *testing.T) {
	release := filepath.Join(t.TempDir(), "go")
	prog, asked := fakeSSH(t, `while [ ! -e '`+release+`' ]; do sleep 0.05; done
echo "kexalgorithms curve25519-sha256,mlkem768x25519-sha256"
`)
	start := time.Now()
	for range 3 {
		if got, opts, err := SSHAsked("asahi"); !errors.Is(err, ErrSSHAsking) || got != "" || opts != nil {
			t.Fatalf("SSHAsked before ssh answered = %q %q, %v; want ErrSSHAsking", got, opts, err)
		}
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("SSHAsked waited %v for an ssh that had not answered", took)
	}
	if err := os.WriteFile(release, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	want := []string{"-o", "KexAlgorithms=mlkem768x25519-sha256,curve25519-sha256"}
	for end := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		got, opts, err := SSHAsked("asahi")
		if errors.Is(err, ErrSSHAsking) && time.Now().Before(end) {
			continue
		}
		if err != nil || got != prog || !slices.Equal(opts, want) {
			t.Errorf("SSHAsked once ssh answered = %q %q, %v; want %q %q", got, opts, err, prog, want)
		}
		break
	}
	// However many asked meanwhile, ssh was asked once.
	if got := asked(); len(got) != 1 {
		t.Errorf("ssh was asked %q, want once", got)
	}
}

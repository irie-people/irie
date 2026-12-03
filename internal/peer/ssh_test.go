package peer

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// TestSSHToAPeerPutsThePostQuantumKeyExchangesFirst: the option names the
// hybrids this machine's ssh knows, the newest first, ahead of the rest of
// ssh's own list ("^"), and never one it doesn't know, which would stop
// ssh; an ssh that knows none gets no option, and runs as it did.
func TestSSHToAPeerPutsThePostQuantumKeyExchangesFirst(t *testing.T) {
	for _, c := range []struct{ name, known, want string }{
		{"OpenSSH 10", "diffie-hellman-group14-sha256\necdh-sha2-nistp256\ncurve25519-sha256\nsntrup761x25519-sha512\nsntrup761x25519-sha512@openssh.com\nmlkem768x25519-sha256\n",
			"KexAlgorithms=^mlkem768x25519-sha256,sntrup761x25519-sha512,sntrup761x25519-sha512@openssh.com"},
		{"OpenSSH 9.6", "ecdh-sha2-nistp256\ncurve25519-sha256\ncurve25519-sha256@libssh.org\nsntrup761x25519-sha512@openssh.com\n",
			"KexAlgorithms=^sntrup761x25519-sha512@openssh.com"},
		{"OpenSSH 8.4", "ecdh-sha2-nistp256\ncurve25519-sha256\nsntrup4591761x25519-sha512@tinyssh.org\n", ""},
		{"a name that only starts like one", "mlkem768x25519-sha256-next\nxmlkem768x25519-sha256\n", ""},
		{"no answer", "", ""},
	} {
		if got := kexOption(c.known); got != c.want {
			t.Errorf("%s: kexOption = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestSSHAsksThisMachinesSSHOnce: the options come from what the machine's
// own ssh says it knows, asked once, with that ssh's full path, so the one
// that was asked is the one that runs wherever PATH differs; and a caller
// that changes its copy changes no one else's.
func TestSSHAsksThisMachinesSSHOnce(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in ssh is a shell script")
	}
	bin := t.TempDir()
	asked := filepath.Join(bin, "asked")
	script := "#!/bin/sh\necho \"$@\" >> '" + asked + "'\nprintf 'curve25519-sha256\\nmlkem768x25519-sha256\\n'\n"
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	want := []string{"-o", "KexAlgorithms=^mlkem768x25519-sha256"}
	prog, got := SSH()
	if prog != filepath.Join(bin, "ssh") || !slices.Equal(got, want) {
		t.Fatalf("SSH = %q %q, want %q %q", prog, got, filepath.Join(bin, "ssh"), want)
	}
	got[1] = "KexAlgorithms=ecdh-sha2-nistp256"
	if prog, again := SSH(); prog != filepath.Join(bin, "ssh") || !slices.Equal(again, want) {
		t.Errorf("SSH after a caller changed its copy = %q %q, want %q %q", prog, again, filepath.Join(bin, "ssh"), want)
	}
	data, err := os.ReadFile(asked)
	if err != nil {
		t.Fatal(err)
	}
	if words := strings.TrimSpace(string(data)); words != "-Q kex" {
		t.Errorf("ssh was asked %q, want one %q", words, "-Q kex")
	}
}

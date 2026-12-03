package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// TestAPairingLinkIsAskedForOverAnSSHThatPutsItsHybridsFirst: irie peer add
// --ssh HOST asks that host for a pairing link over ssh, with no prompt to
// answer, and with the key exchanges ssh would offer that host, its
// post-quantum hybrids first. The host comes after "--", so that one which
// looks like an option, as from a pasted command, is refused by ssh as a
// host and never read as an option, which could run a command here.
func TestAPairingLinkIsAskedForOverAnSSHThatPutsItsHybridsFirst(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in ssh is a shell script")
	}
	bin := t.TempDir()
	script := "#!/bin/sh\n[ \"$1\" = -G ] && [ \"$2\" = -- ] && [ \"$3\" = asahi-for-a-link ] || { echo 'hostname contains invalid characters' >&2; exit 255; }\necho 'kexalgorithms ecdh-sha2-nistp256,mlkem768x25519-sha256'\n"
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	prog, args, err := linkCommand("asahi-for-a-link", "/home/alice/bin/irie")
	want := []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "KexAlgorithms=mlkem768x25519-sha256,ecdh-sha2-nistp256",
		"--", "asahi-for-a-link", "/home/alice/bin/irie remote pair --link"}
	if err != nil || prog != filepath.Join(bin, "ssh") || !slices.Equal(args, want) {
		t.Errorf("linkCommand = %q %q, %v; want %q %q", prog, args, err, filepath.Join(bin, "ssh"), want)
	}

	const odd = "-oProxyCommand=touch /home/alice/ran"
	prog, args, err = linkCommand(odd, "irie")
	want = []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "--", odd, "irie remote pair --link"}
	if err == nil || prog != "ssh" || !slices.Equal(args, want) {
		t.Errorf("linkCommand for a host that looks like an option = %q %q, %v; want plain ssh, %q and ssh's refusal", prog, args, err, want)
	}
}

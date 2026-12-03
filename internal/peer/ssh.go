package peer

import (
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Irie reaches a peer over ssh as well as over HTTPS: to fetch a branch,
// to forward a port to its llama-server, for a shell beside its session
// and for a pairing link. Each of those agrees its key with a post-quantum
// hybrid wherever both ends have one, so what crosses the network today
// can't be read later by someone who recorded it and gets a quantum
// computer. OpenSSH has put a hybrid first by itself since 9.0, but a
// system's own ssh config can put a classical one ahead of it, as macOS's
// does (/etc/ssh/crypto/apple.conf, "KexAlgorithms ^ecdh-sha2-nistp256"),
// and every link from such a machine then agreed P-256. So each ssh Irie
// runs names the hybrids first itself: a value on the command line is the
// first ssh obtains, and the first is the one it keeps (ssh_config(5)).

// sshHybrids are OpenSSH's post-quantum hybrid key exchanges, the newest
// first: ML-KEM-768 with X25519 (OpenSSH 9.9), then Streamlined NTRU Prime
// with X25519, under the name it was standardised by (9.9) and the one it
// came with (8.5).
var sshHybrids = []string{"mlkem768x25519-sha256", "sntrup761x25519-sha512", "sntrup761x25519-sha512@openssh.com"}

// kexOption is the ssh option that puts the hybrids this machine's ssh
// knows ahead of the rest of its own list, or "" when it knows none; known
// is what `ssh -Q kex` printed. The "^" keeps every key exchange ssh would
// offer anyway, after them, so a peer whose sshd has no hybrid still
// answers, on a classical one. Only names this ssh knows are named: one it
// doesn't would stop it before it connects ("Bad SSH2 KexAlgorithms").
func kexOption(known string) string {
	have := strings.Fields(known)
	var first []string
	for _, k := range sshHybrids {
		if slices.Contains(have, k) {
			first = append(first, k)
		}
	}
	if len(first) == 0 {
		return ""
	}
	return "KexAlgorithms=^" + strings.Join(first, ",")
}

// asked is this machine's ssh, asked once what it knows: the program and
// the option its answer gives.
var asked = sync.OnceValues(func() (string, []string) {
	prog := "ssh"
	if p, err := exec.LookPath(prog); err == nil && filepath.IsAbs(p) {
		prog = p
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, prog, "-Q", "kex").Output()
	if err != nil {
		return "ssh", nil
	}
	if o := kexOption(string(out)); o != "" {
		return prog, []string{"-o", o}
	}
	return "ssh", nil
})

// SSH is the ssh that reaches a peer, and the words it takes before the
// peer's name: the post-quantum key exchanges first. The program is the
// one that was asked, by its full path, so that the same one runs where
// PATH is another, as in a tmux pane: a second ssh there, from before
// OpenSSH 9.9, would know none of the newer names and stop. Where this
// machine has no ssh, or one that knows no hybrid, it is plain "ssh" with
// no words, which then runs as it did.
func SSH() (program string, options []string) {
	program, options = asked()
	return program, slices.Clone(options)
}

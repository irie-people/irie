package peer

import (
	"context"
	"errors"
	"fmt"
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
// and every link from such a machine then agreed P-256.
//
// So Irie asks ssh which key exchanges it would offer the peer, as the
// user's and the system's config have them for that host (ssh -G), and
// where a classical one stands ahead of a hybrid, it runs ssh with the same
// list, its hybrids moved to the front: a value on the command line is the
// first ssh obtains, and the first is the one it keeps (ssh_config(5)).
// Nothing is added to the list and nothing is taken from it. A host the
// config holds to a few key exchanges is held to them still, one it allows
// an old key exchange keeps it, and one whose list has no hybrid gets none:
// the list is the user's, and only its order is Irie's.

// sshHybrids are OpenSSH's post-quantum hybrid key exchanges: ML-KEM with
// an elliptic curve (draft-ietf-sshm-mlkem-hybrid-kex; the first of them
// since OpenSSH 9.9) and Streamlined NTRU Prime with X25519, under the name
// it was standardised by (RFC 9941; 9.9) and the one it came with (8.5).
var sshHybrids = []string{
	"mlkem768x25519-sha256", "mlkem768nistp256-sha256", "mlkem1024nistp384-sha384",
	"sntrup761x25519-sha512", "sntrup761x25519-sha512@openssh.com",
}

// hybridsFirst is the ssh option that moves the hybrids among offered, the
// key exchanges ssh would offer a host in its order, ahead of the others,
// each kind in the order it had. It is "" when nothing has to move: ssh
// offers no hybrid, or no classical key exchange stands ahead of one.
func hybridsFirst(offered []string) string {
	var first, rest []string
	for _, k := range offered {
		if slices.Contains(sshHybrids, k) {
			first = append(first, k)
		} else {
			rest = append(rest, k)
		}
	}
	list := append(first, rest...)
	if len(first) == 0 || slices.Equal(list, offered) {
		return ""
	}
	return "KexAlgorithms=" + strings.Join(list, ",")
}

// offered reads the key exchanges out of what `ssh -G HOST` printed: the
// names on its kexalgorithms line, in ssh's order. A name with anything in
// it but what a key exchange's name has is an answer Irie does not use.
func offered(config string) ([]string, error) {
	for _, line := range strings.Split(config, "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		if !strings.EqualFold(key, "kexalgorithms") {
			continue
		}
		names := strings.Split(strings.TrimSpace(value), ",")
		for _, n := range names {
			if n == "" || strings.ContainsFunc(n, func(r rune) bool {
				return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("@._+-", r))
			}) {
				return nil, fmt.Errorf("ssh named a key exchange that is no name: %q", n)
			}
		}
		return names, nil
	}
	return nil, errors.New("ssh named no key exchanges")
}

const (
	// sshAskTimeout bounds one question to ssh, which answers in a few
	// milliseconds.
	sshAskTimeout = 5 * time.Second
	// sshFresh is how long ssh's answer for a host is used before ssh is
	// asked again, so a change to its config is followed within a minute.
	sshFresh = time.Minute
	// sshRetry is how soon an ssh that did not answer is asked again.
	sshRetry = 10 * time.Second
)

// sshAnswer is what ssh said it would offer a host, as Irie runs it: the
// program, the words before the host's name, and why it has none if ssh
// did not say.
type sshAnswer struct {
	program string
	options []string
	err     error
	at      time.Time
}

// fresh reports whether a is still to be used at now.
func (a sshAnswer) fresh(now time.Time) bool {
	if a.err != nil {
		return now.Sub(a.at) < sshRetry
	}
	return now.Sub(a.at) < sshFresh
}

// sshAnswers are ssh's answers by host, and the hosts it is being asked
// about now: one question at a time for a host, whoever asks.
var sshAnswers = struct {
	sync.Mutex
	known  map[string]sshAnswer
	asking map[string]chan struct{}
}{known: map[string]sshAnswer{}, asking: map[string]chan struct{}{}}

// sshNow is the clock answers age by. Tests have their own.
var sshNow = time.Now

// askSSH asks this machine's ssh which key exchanges it would offer host.
// An ssh that says a classical one stands ahead of a hybrid is run by its
// full path with the list it gave, the hybrids first: by its full path, so
// that the ssh that was asked is the one that runs where PATH is another,
// as in a tmux pane, since another's list may differ. Otherwise it is plain
// "ssh" with no words, which runs as it always did.
func askSSH(host string) sshAnswer {
	a := sshAnswer{program: "ssh", at: sshNow()}
	prog, err := exec.LookPath("ssh")
	if err != nil {
		a.err = err
		return a
	}
	if !filepath.IsAbs(prog) {
		a.err = fmt.Errorf("ssh is at %s, which is not a full path", prog)
		return a
	}
	ctx, cancel := context.WithTimeout(context.Background(), sshAskTimeout)
	defer cancel()
	// "--" ends the options, so that no host is read as one.
	cmd := exec.CommandContext(ctx, prog, "-G", "--", host)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		a.err = fmt.Errorf("ssh -G: %w", err)
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if said := strings.TrimSpace(string(exit.Stderr)); said != "" {
				a.err = fmt.Errorf("ssh -G: %w: %s", err, said[strings.LastIndexByte(said, '\n')+1:])
			}
		}
		return a
	}
	names, err := offered(string(out))
	if err != nil {
		a.err = err
		return a
	}
	if o := hybridsFirst(names); o != "" {
		a.program, a.options = prog, []string{"-o", o}
	}
	return a
}

// SSH is the ssh that reaches the peer at host, and the words it takes
// before the host's name: the key exchanges ssh would offer that host, its
// post-quantum hybrids first, when they are not first already. ssh is asked
// at most once a minute for a host, and SSH waits for its answer. When ssh
// does not say, SSH returns why, with plain "ssh" and no words, so that the
// link still runs, as the user's ssh is set up; it is asked again within
// seconds.
func SSH(host string) (program string, options []string, err error) {
	for {
		sshAnswers.Lock()
		if a, ok := sshAnswers.known[host]; ok && a.fresh(sshNow()) {
			sshAnswers.Unlock()
			return a.program, slices.Clone(a.options), a.err
		}
		wait, asking := sshAnswers.asking[host]
		if !asking {
			wait = make(chan struct{})
			sshAnswers.asking[host] = wait
			sshAnswers.Unlock()
			a := askSSH(host)
			sshAnswers.Lock()
			sshAnswers.known[host] = a
			delete(sshAnswers.asking, host)
			sshAnswers.Unlock()
			close(wait)
			return a.program, slices.Clone(a.options), a.err
		}
		sshAnswers.Unlock()
		<-wait
	}
}

// ErrSSHAsking is SSHAsked's answer while ssh is still being asked.
var ErrSSHAsking = errors.New("ssh is being asked which key exchanges it offers")

// SSHAsked is SSH for a caller that can't wait, as one that holds a lock:
// it answers at once. Without an answer still good for host, it starts
// asking ssh and returns ErrSSHAsking, for the caller to come back.
func SSHAsked(host string) (program string, options []string, err error) {
	sshAnswers.Lock()
	a, ok := sshAnswers.known[host]
	ok = ok && a.fresh(sshNow())
	sshAnswers.Unlock()
	if !ok {
		go SSH(host)
		return "", nil, ErrSSHAsking
	}
	return a.program, slices.Clone(a.options), a.err
}

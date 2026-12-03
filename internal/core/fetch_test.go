package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/testutil"
)

func TestAPeersFinishedWorkIsFetchedBackBesideYourBranches(t *testing.T) {
	testutil.IsolateGit(t)
	defer func(f func(string, string) string) { peerGitURL = f }(peerGitURL)
	peerGitURL = func(_, path string) string { return path } // the peer's checkout, on disk

	// The checkout on the other machine, where a task left a commit on its
	// branch; and the repo of the same name here, with a branch of its own
	// that happens to have that name.
	there := testutil.NewRepo(t, filepath.Join(t.TempDir(), "irie"), map[string]string{"a.txt": "one\n"})
	testutil.Git(t, there, "checkout", "-q", "-b", "irie/fix-x")
	testutil.WriteFiles(t, there, map[string]string{"a.txt": "two\n"})
	testutil.Git(t, there, "commit", "-q", "-am", "Fix x")
	work := testutil.Git(t, there, "rev-parse", "HEAD")
	testutil.Git(t, there, "checkout", "-q", "main")
	here := filepath.Join(t.TempDir(), "irie")
	testutil.Git(t, filepath.Dir(here), "clone", "-q", there, here)
	testutil.Git(t, here, "branch", "irie/fix-x", "main")
	mine := testutil.Git(t, here, "rev-parse", "irie/fix-x")

	c := newPeerCore(t)
	c.cfg().Repos.Aliases = map[string]string{"irie": here}
	p := &peerState{name: "Asahi", up: true, stop: func() {}, rows: map[string]ipc.Session{},
		fetchq: make(chan ipc.Session, 8), done: map[string]bool{}, fetched: map[string]fetched{}}
	p.conf.SSH = "asahi"
	c.peers = map[string]*peerState{"Asahi": p}
	stop := make(chan struct{})
	defer close(stop)
	go c.fetchLoop(p, stop)

	// The turn runs, then ends: its branch is fetched, and the row says so.
	row := ipc.Session{ID: "s1", Name: "fix x", State: ipc.StateWorking, Repo: there, Branch: "irie/fix-x"}
	c.peerFrame(p, ipc.Frame{T: ipc.FrameSnapshot, Sessions: []ipc.Session{row}})
	row.State = ipc.StateDone
	c.peerFrame(p, ipc.Frame{T: ipc.FrameUpsert, Session: &row})
	testutil.Eventually(t, 20*time.Second, "the work was never fetched", func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return p.fetched["s1"].head != ""
	})
	if got := testutil.Git(t, here, "rev-parse", "refs/remotes/Asahi/irie/fix-x"); got != work {
		t.Errorf("fetched %s, want %s", got, work)
	}
	if got := testutil.Git(t, here, "rev-parse", "irie/fix-x"); got != mine {
		t.Errorf("the branch of this machine's moved to %s", got)
	}
	c.mu.Lock()
	detail := c.list()[0].Detail
	c.mu.Unlock()
	if detail != "on Asahi · done · fetched as Asahi/irie/fix-x" {
		t.Errorf("detail = %q", detail)
	}

	// irie peer fetch does it at once, and says why it can't.
	got := c.fetchNow("Asahi/s1")
	if len(got) != 1 || got[0].Ref != "Asahi/irie/fix-x" || got[0].Head != work || got[0].Problem != "" {
		t.Errorf("fetch now = %+v", got)
	}
	c.mu.Lock()
	p.conf.SSH = ""
	c.mu.Unlock()
	if got := c.fetchNow("all"); len(got) != 1 || !strings.Contains(got[0].Problem, "--ssh") {
		t.Errorf("without an ssh name: %+v", got)
	}
	c.mu.Lock()
	p.conf.SSH = "asahi"
	p.rows["s2"] = ipc.Session{ID: "s2", State: ipc.StateDone, Repo: "/home/alice/src/website", Branch: "irie/copy"}
	c.mu.Unlock()
	if got := c.fetchNow("Asahi/s2"); len(got) != 1 || !strings.Contains(got[0].Problem, "no repo here called website") {
		t.Errorf("a repo this machine lacks: %+v", got)
	}
}

// TestGitReachesAPeerOverAnSSHThatNamesItsKeyExchangesFirst: the ssh git
// fetches a peer's branch with answers no prompt and takes the key
// exchange option; with no option, as for a peer whose key exchanges ssh
// has in order already, it is the ssh it was. Git runs it through a shell,
// so it is one command whatever the path of the ssh that was asked has in
// it: each kind of thing a shell would act on is a word of its own there,
// and runs nothing.
func TestGitReachesAPeerOverAnSSHThatNamesItsKeyExchangesFirst(t *testing.T) {
	opts := []string{"-o", testSSHOption}
	if got, want := gitSSH("ssh", opts), "ssh -o BatchMode=yes -o ConnectTimeout=10 -o "+testSSHOption; got != want {
		t.Errorf("gitSSH = %q, want %q", got, want)
	}
	if got, want := gitSSH("ssh", nil), "ssh -o BatchMode=yes -o ConnectTimeout=10"; got != want {
		t.Errorf("gitSSH with no option = %q, want %q", got, want)
	}
	// words is what a shell makes of a command line: its words, each
	// ended by a NUL.
	words := func(line string) string {
		t.Helper()
		out, err := exec.Command("sh", "-c", `printf '%s\0' `+line).Output()
		if err != nil {
			t.Fatalf("a shell could not read %q: %v", line, err)
		}
		return string(out)
	}
	ran := filepath.Join(t.TempDir(), "ran")
	for _, dir := range []string{
		"/home/alice/my tools",
		"/home/alice/it's",
		`/home/alice/"quoted"`,
		"/home/alice/a;touch " + ran,
		"/home/alice/a&&touch " + ran,
		"/home/alice/a|touch " + ran,
		"/home/alice/a||touch " + ran,
		"/home/alice/$(touch " + ran + ")",
		"/home/alice/`touch " + ran + "`",
		"/home/alice/${IFS}touch${IFS}" + ran,
		"/home/alice/{touch," + ran + "}",
		"/home/alice/a\ntouch " + ran,
		"/home/alice/a>" + ran,
		"/home/alice/a<" + ran,
		`/home/alice/a\b`,
		"/home/alice/*",
		"/home/alice/~",
		"/home/alice/#a",
		"/home/alice/a b'c\"d$e`f",
	} {
		prog := dir + "/ssh"
		want := strings.Join([]string{prog, "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", testSSHOption}, "\x00") + "\x00"
		if got := words(gitSSH(prog, opts)); got != want {
			t.Errorf("an ssh at %q: a shell reads the words %q, want %q", prog, got, want)
		}
	}
	// An option is quoted the same way, should ssh ever name one with
	// more in it than a name has.
	odd := []string{"-o", "KexAlgorithms=a,b;touch " + ran, ""}
	want := strings.Join(append([]string{"ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=10"}, odd...), "\x00") + "\x00"
	if got := words(gitSSH("ssh", odd)); got != want {
		t.Errorf("an odd option: a shell reads the words %q, want %q", got, want)
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("reading the command line ran what was in it")
	}
}

// TestTheCoresSSHIsTheMachinesAsked: outside these tests the core's ssh is
// peer.SSH, which asks the machine's own ssh what it would offer the peer
// and puts its hybrids first; git then runs that ssh, by its path.
func TestTheCoresSSHIsTheMachinesAsked(t *testing.T) {
	bin := t.TempDir()
	script := "#!/bin/sh\n[ \"$1\" = -G ] && [ \"$2\" = -- ] && [ \"$3\" = asked-by-the-core ] || exit 64\necho 'kexalgorithms ecdh-sha2-nistp256,mlkem768x25519-sha256,curve25519-sha256'\n"
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	prog, opts, err := machineSSH("asked-by-the-core")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-o", "KexAlgorithms=mlkem768x25519-sha256,ecdh-sha2-nistp256,curve25519-sha256"}
	if prog != filepath.Join(bin, "ssh") || !slices.Equal(opts, want) {
		t.Fatalf("the core's ssh = %q %q, want %q %q", prog, opts, filepath.Join(bin, "ssh"), want)
	}
	if got, want := gitSSH(prog, opts), prog+" -o BatchMode=yes -o ConnectTimeout=10 -o "+want[1]; got != want {
		t.Errorf("git's ssh = %q, want %q", got, want)
	}
}

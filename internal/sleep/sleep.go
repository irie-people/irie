// Package sleep keeps the jobs of the arch agents' sleep (DESIGN §4.11):
// the turn on the machine, which one night job holds at a time, so two
// never load models at once, and what each job did the night it last ran.
// The core's jobs take the turn as a script's do, through `irie ctl sleep
// --turn`.
package sleep

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/irie-people/irie/internal/filetx"
)

// Dir is where the turn and the jobs' records are kept, in Irie's state
// folder.
func Dir(state string) string { return filepath.Join(state, "sleep") }

// name is a job's name: a word or a few joined by hyphens, as a file's
// name.
var name = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)

// CheckName says what is wrong with a job's name, nil when it is fine.
func CheckName(n string) error {
	if !name.MatchString(n) {
		return fmt.Errorf("a job's name is lower case letters, digits and hyphens, at most 40, not %q", n)
	}
	return nil
}

// A Record is what a job did the night it last ran.
type Record struct {
	Name    string    `json:"name"`
	Night   time.Time `json:"night"`             // the night it ran in: its shift's start
	Started time.Time `json:"started"`           // when it started
	Ended   time.Time `json:"ended,omitzero"`    // when it ended, once it has
	Exit    int       `json:"exit,omitempty"`    // its exit status, once it ended
	Stopped string    `json:"stopped,omitempty"` // why it was stopped before it was done, when it was
	Back    bool      `json:"back,omitempty"`    // it was stopped as the user came back: its night is not spent
	PID     int       `json:"pid,omitempty"`     // the process that ran it
}

// NotYet is the exit status by which a night job says not yet, such as
// while the agent it trains is still at work: EX_TEMPFAIL, which
// sysexits(3) gives a failure to try again later. Its night is not spent,
// and it runs again at its next try.
const NotYet = 75

// Spent says whether the record's job has had its night: it ran in night
// or later, did not say not yet, and was not stopped as the user came
// back, which leaves it to sleep again once they are away.
func (r Record) Spent(night time.Time) bool {
	ended := !r.Ended.IsZero()
	return !r.Night.Before(night) && !(ended && r.Back) && !(ended && r.Exit == NotYet && r.Stopped == "")
}

// Note is what came of the record's night, in a few words.
func (r Record) Note() string {
	switch {
	case r.Ended.IsZero() && r.PID > 0 && alive(r.PID):
		return "running since " + r.Started.Format("15:04")
	case r.Ended.IsZero():
		return "stopped with no word, started " + r.Started.Format("15:04")
	case r.Stopped != "" && r.Back:
		return fmt.Sprintf("stopped after %s: %s; it sleeps again once you are away", minutes(r.Ended.Sub(r.Started)), r.Stopped)
	case r.Stopped != "":
		return fmt.Sprintf("stopped after %s: %s", minutes(r.Ended.Sub(r.Started)), r.Stopped)
	case r.Exit == NotYet:
		return "not yet at " + r.Ended.Format("15:04") + ": it tries again at its next run"
	case r.Exit != 0:
		return fmt.Sprintf("failed after %s, exit status %d", minutes(r.Ended.Sub(r.Started)), r.Exit)
	}
	return "done in " + minutes(r.Ended.Sub(r.Started))
}

// minutes is a stretch as a person reads it: 41 min, or under a minute.
func minutes(d time.Duration) string {
	if d < time.Minute {
		return "under a minute"
	}
	return fmt.Sprintf("%d min", int(d.Minutes()))
}

// alive says whether process pid is running.
func alive(pid int) bool {
	p, err := os.FindProcess(pid)
	return err == nil && p.Signal(syscall.Signal(0)) == nil
}

// Records reads the jobs' records, by name.
func Records(dir string) []Record {
	ms, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	var out []Record
	for _, m := range ms {
		if filepath.Base(m) == turnFile {
			continue
		}
		b, err := os.ReadFile(m)
		var r Record
		if err != nil || json.Unmarshal(b, &r) != nil || CheckName(r.Name) != nil {
			continue
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Record) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// Last is the record of job n, false before its first night.
func Last(dir, n string) (Record, bool) {
	b, err := os.ReadFile(filepath.Join(dir, n+".json"))
	var r Record
	if err != nil || json.Unmarshal(b, &r) != nil {
		return Record{}, false
	}
	return r, true
}

// Save keeps r as its job's record.
func Save(dir string, r Record) error {
	if err := CheckName(r.Name); err != nil {
		return err
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return filetx.WriteFile(filepath.Join(dir, r.Name+".json"), append(b, '\n'), 0o600)
}

// A Turn is who has the turn on the machine, and since when.
type Turn struct {
	Name  string    `json:"name"`
	PID   int       `json:"pid"`
	Since time.Time `json:"since"`
}

// turnFile says who has the turn, beside the lock that holds it.
const turnFile = "turn.json"

// ErrBusy is Take's error when another job has the turn.
var ErrBusy = errors.New("another job has the turn")

// Take takes the turn for job n, unless another has it, and returns how to
// give it back. The turn is a lock on a file, which the system lets go of
// when its process ends, so a job that dies never keeps it.
func Take(dir, n string, now time.Time) (release func(), err error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := filetx.Lock(filepath.Join(dir, "turn.lock"), 0)
	if errors.Is(err, filetx.ErrBusy) {
		if t, ok := readTurn(dir); ok {
			return nil, fmt.Errorf("%w: %s, since %s", ErrBusy, t.Name, t.Since.Format("15:04"))
		}
		return nil, ErrBusy
	}
	if err != nil {
		return nil, err
	}
	b, _ := json.Marshal(Turn{Name: n, PID: os.Getpid(), Since: now})
	if err := filetx.Replace(filepath.Join(dir, turnFile), b, 0o600); err != nil {
		f.Close()
		return nil, err
	}
	return func() {
		os.Remove(filepath.Join(dir, turnFile))
		f.Close()
	}, nil
}

// Holder is who has the turn now, false when no one has.
func Holder(dir string) (Turn, bool) {
	f, err := filetx.Lock(filepath.Join(dir, "turn.lock"), 0)
	if err == nil {
		f.Close()
		return Turn{}, false
	}
	if !errors.Is(err, filetx.ErrBusy) {
		return Turn{}, false
	}
	t, ok := readTurn(dir)
	if !ok {
		t = Turn{Name: "a job"}
	}
	return t, true
}

func readTurn(dir string) (Turn, bool) {
	b, err := os.ReadFile(filepath.Join(dir, turnFile))
	var t Turn
	if err != nil || json.Unmarshal(b, &t) != nil || t.Name == "" {
		return Turn{}, false
	}
	return t, true
}

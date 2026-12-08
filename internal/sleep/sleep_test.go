package sleep

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var night = time.Date(2026, 12, 8, 23, 0, 0, 0, time.UTC)

func TestANameIsAFileName(t *testing.T) {
	for _, n := range []string{"mikael", "game-architect", "a1"} {
		if err := CheckName(n); err != nil {
			t.Errorf("%q: %v", n, err)
		}
	}
	for _, n := range []string{"", "Mikael", "../x", "-x", "a b", "x.json", strings.Repeat("a", 41)} {
		if CheckName(n) == nil {
			t.Errorf("%q is taken as a name", n)
		}
	}
}

func TestRecordsKeepEachJobsLastNight(t *testing.T) {
	dir := t.TempDir()
	if _, ok := Last(dir, "mikael"); ok {
		t.Error("a record before the first night")
	}
	done := Record{Name: "mikael", Night: night, Started: night.Add(20 * time.Minute), Ended: night.Add(61 * time.Minute)}
	failed := Record{Name: "builder", Night: night, Started: night, Ended: night.Add(30 * time.Second), Exit: 2}
	for _, r := range []Record{done, failed} {
		if err := Save(dir, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := Save(dir, Record{Name: "../escape"}); err == nil {
		t.Error("a record saved under a path for a name")
	}
	// The turn's file and a stray one are no job's record.
	os.WriteFile(filepath.Join(dir, turnFile), []byte(`{"name":"mikael"}`), 0o600)
	os.WriteFile(filepath.Join(dir, "junk.json"), []byte(`not json`), 0o600)
	rs := Records(dir)
	if len(rs) != 2 || rs[0].Name != "builder" || rs[1].Name != "mikael" {
		t.Fatalf("records: %+v", rs)
	}
	if got, ok := Last(dir, "mikael"); !ok || !got.Night.Equal(night) {
		t.Errorf("mikael's last night: %+v, %v", got, ok)
	}
	for _, c := range []struct {
		r    Record
		want string
	}{
		{done, "done in 41 min"},
		{failed, "failed after under a minute, exit status 2"},
		{Record{Started: night, Ended: night.Add(2 * time.Hour), Stopped: "the night's hours ended", Exit: -1}, "stopped after 120 min: the night's hours ended"},
		{Record{Started: night, PID: os.Getpid()}, "running since 23:00"},
		{Record{Started: night}, "stopped with no word, started 23:00"},
	} {
		if got := c.r.Note(); got != c.want {
			t.Errorf("%+v: %q, want %q", c.r, got, c.want)
		}
	}
}

func TestOneJobHasTheTurnAtATime(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sleep")
	if _, ok := Holder(dir); ok {
		t.Error("a turn held before any job took it")
	}
	release, err := Take(dir, "mikael", night)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := Holder(dir); !ok || got.Name != "mikael" || got.PID != os.Getpid() || !got.Since.Equal(night) {
		t.Errorf("the holder: %+v, %v", got, ok)
	}
	if _, err := Take(dir, "raphael", night); !errors.Is(err, ErrBusy) || !strings.Contains(err.Error(), "mikael, since 23:00") {
		t.Errorf("a second job's take: %v", err)
	}
	release()
	if _, ok := Holder(dir); ok {
		t.Error("the turn held after its release")
	}
	again, err := Take(dir, "raphael", night)
	if err != nil {
		t.Fatalf("the turn after its release: %v", err)
	}
	again()
}

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/irie-people/irie/internal/council"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/sleep"
)

func TestANightJobRunsOnceANightInItsTurn(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sleep")
	night := time.Now().Add(-time.Hour)
	s := &ipc.ArchSleep{Asleep: true, Night: night, Until: time.Now().Add(time.Hour), Away: "15m0s"}
	asleep := func() (*ipc.ArchSleep, error) { return s, nil }
	out := filepath.Join(t.TempDir(), "until")
	var w bytes.Buffer
	if err := sleepTurn(&w, dir, "mikael", []string{"sh", "-c", `echo "$IRIE_SLEEP_UNTIL" > "$0"`, out}, s, asleep); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(out); strings.TrimSpace(string(b)) != s.Until.Format(time.RFC3339) {
		t.Errorf("the job was told the night ends %q", b)
	}
	r, ok := sleep.Last(dir, "mikael")
	if !ok || !r.Night.Equal(night) || r.Ended.IsZero() || r.Exit != 0 || r.Stopped != "" || !strings.Contains(w.String(), "mikael: done in under a minute.") {
		t.Fatalf("its record: %+v, %v; said %q", r, ok, w.String())
	}
	// Not twice a night.
	w.Reset()
	if err := sleepTurn(&w, dir, "mikael", []string{"sh", "-c", "exit 9"}, s, asleep); err != nil || !strings.Contains(w.String(), "slept tonight already") {
		t.Errorf("a second run: %v, %q", err, w.String())
	}
	// A job that says not yet (75) has not had its night.
	w.Reset()
	if err := sleepTurn(&w, dir, "waiter", []string{"sh", "-c", "exit 75"}, s, asleep); err != nil || !strings.Contains(w.String(), "waiter: not yet at ") {
		t.Errorf("not yet: %v, %q", err, w.String())
	}
	if err := sleepTurn(&w, dir, "waiter", []string{"true"}, s, asleep); err != nil || !strings.Contains(w.String(), "waiter: done in under a minute.") {
		t.Errorf("its next try: %v, %q", err, w.String())
	}
	if err := sleepTurn(&w, dir, "waiter", []string{"true"}, s, asleep); err != nil || !strings.Contains(w.String(), "waiter slept tonight already") {
		t.Errorf("once done: %v, %q", err, w.String())
	}
	// A job that fails says so.
	if err := sleepTurn(&w, dir, "builder", []string{"sh", "-c", "exit 3"}, s, asleep); err == nil || !strings.Contains(err.Error(), "exit status 3") {
		t.Errorf("a failed job: %v", err)
	}
	// Not in another job's turn.
	release, err := sleep.Take(dir, "game-architect", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	w.Reset()
	if err := sleepTurn(&w, dir, "chain", []string{"true"}, s, asleep); err != nil || !strings.Contains(w.String(), "chain waits its turn: another job has the turn: game-architect") {
		t.Errorf("a job in another's turn: %v, %q", err, w.String())
	}
	release()
	if _, ok := sleep.Last(dir, "chain"); ok {
		t.Error("a job that waited has a record")
	}
	// Not while the arch agents are awake.
	awake := *s
	awake.Asleep, awake.Idle = false, "2m0s"
	awake.Night = time.Now().Add(-time.Hour)
	w.Reset()
	if err := sleepTurn(&w, dir, "chain", []string{"true"}, &awake, asleep); err != nil || !strings.Contains(w.String(), "you were at the computer 2m0s ago") {
		t.Errorf("a job while awake: %v, %q", err, w.String())
	}
	// Not under an arch agent's name, or one that is no file's.
	for _, name := range []string{"raphael", "../x"} {
		if err := sleepTurn(&w, dir, name, []string{"true"}, s, asleep); err == nil {
			t.Errorf("a job named %q ran", name)
		}
	}
}

func TestANightJobStopsWhenTheNightEnds(t *testing.T) {
	sleepGrace, sleepLook = 200*time.Millisecond, 50*time.Millisecond
	defer func() { sleepGrace, sleepLook = time.Minute, time.Minute }()
	dir := t.TempDir()
	s := &ipc.ArchSleep{Asleep: true, Night: time.Now().Add(-time.Hour), Until: time.Now().Add(150 * time.Millisecond)}
	var w bytes.Buffer
	start := time.Now()
	// A job that ignores the ask to stop is killed after the grace.
	if err := sleepTurn(&w, dir, "stubborn", []string{"sh", "-c", `trap '' TERM; sleep 30`}, s, func() (*ipc.ArchSleep, error) { return s, nil }); err != nil {
		t.Fatal(err)
	}
	r, _ := sleep.Last(dir, "stubborn")
	if r.Stopped != "the night's hours ended" || time.Since(start) > 10*time.Second {
		t.Errorf("its record: %+v after %s", r, time.Since(start))
	}
	// The user coming back asks it to stop too.
	s2 := &ipc.ArchSleep{Asleep: true, Night: time.Now().Add(-time.Hour), Until: time.Now().Add(time.Hour)}
	back := *s2
	back.Asleep = false
	if err := sleepTurn(&w, dir, "polite", []string{"sleep", "30"}, s2, func() (*ipc.ArchSleep, error) { return &back, nil }); err != nil {
		t.Fatal(err)
	}
	if r, _ := sleep.Last(dir, "polite"); r.Stopped != "you came back to the computer" || !strings.Contains(r.Note(), "stopped after under a minute: you came back") {
		t.Errorf("its record: %+v", r)
	}
}

func TestTheSleepReportReadsPlainly(t *testing.T) {
	night := time.Date(2026, 12, 8, 23, 0, 0, 0, time.Local)
	s := ipc.ArchSleep{Asleep: true, Night: night, Until: night.Add(8 * time.Hour), Away: "15m0s", Model: "qwen3:4b",
		Turn:     &ipc.SleepTurn{Name: "mikael", Since: night.Add(20 * time.Minute)},
		Sleepers: []ipc.Sleeper{{Name: "raphael", Night: night, Note: "1 lesson waiting for your word"}, {Name: "raguel"}, {Name: "mikael", Job: true, Night: night, Note: "running since 23:20"}}}
	var w bytes.Buffer
	printSleep(&w, s, night.Add(time.Hour))
	for _, want := range []string{"sleep from 23:00 to 07:00, once you have been away 15m0s", "They sleep now, until 07:00.", "Their local model: qwen3:4b.", "mikael has the machine's turn, since 23:20.",
		"❤️‍🩹: last slept 8 Dec: 1 lesson waiting for your word", "🤝: no night yet\n", "- mikael (night job): last slept 8 Dec: running since 23:20"} {
		if !strings.Contains(w.String(), want) {
			t.Errorf("no %q in:\n%s", want, w.String())
		}
	}
	w.Reset()
	s.Asleep = false
	printSleep(&w, s, night.Add(13*time.Hour))
	if !strings.Contains(w.String(), "They are awake: they sleep next from 23:00, once you have been away 15m0s.") {
		t.Errorf("awake:\n%s", w.String())
	}
}

func TestANightJobWaitsWhileAnArchAgentHasNotSlept(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sleep")
	night := time.Now().Add(-time.Hour)
	s := &ipc.ArchSleep{Asleep: true, Night: night, Until: time.Now().Add(time.Hour), Away: "15m0s",
		Sleepers: []ipc.Sleeper{{Name: "gabriel", Night: night}, {Name: "raphael", Due: true}, {Name: "raguel", Due: true}, {Name: "mikael", Job: true, Due: true}}}
	asleep := func() (*ipc.ArchSleep, error) { return s, nil }
	ran := filepath.Join(t.TempDir(), "ran")
	var w bytes.Buffer
	want := "chain waits: the arch agents sleep first, and " + council.Seat("raphael") + " and " + council.Seat("raguel") + " have not slept yet."
	if err := sleepTurn(&w, dir, "chain", []string{"touch", ran}, s, asleep); err != nil || !strings.Contains(w.String(), want) {
		t.Fatalf("while two have not slept: %v, %q", err, w.String())
	}
	if _, err := os.Stat(ran); err == nil {
		t.Error("the job ran before the arch agents slept")
	}
	if _, ok := sleep.Last(dir, "chain"); ok {
		t.Error("a job that waited spent its night")
	}
	s.Sleepers[2].Due = false
	w.Reset()
	if err := sleepTurn(&w, dir, "chain", []string{"touch", ran}, s, asleep); err != nil || !strings.Contains(w.String(), council.Seat("raphael")+" has not slept yet.") {
		t.Fatalf("while one has not slept: %v, %q", err, w.String())
	}
	// Once they slept, it runs.
	s.Sleepers[1].Due = false
	w.Reset()
	if err := sleepTurn(&w, dir, "chain", []string{"touch", ran}, s, asleep); err != nil || !strings.Contains(w.String(), "chain: done in under a minute.") {
		t.Fatalf("once they slept: %v, %q", err, w.String())
	}
	if _, err := os.Stat(ran); err != nil {
		t.Error("the job did not run once they slept")
	}
	// The night of a named agent that sleeps first of all waits for none.
	s.Sleepers[1].Due, s.First = true, []string{"front"}
	w.Reset()
	if err := sleepTurn(&w, dir, "front", []string{"true"}, s, asleep); err != nil || !strings.Contains(w.String(), "front: done in under a minute.") {
		t.Fatalf("a first night: %v, %q", err, w.String())
	}
}

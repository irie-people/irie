package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/council"
	"github.com/irie-people/irie/internal/ipc"
	"github.com/irie-people/irie/internal/paths"
	"github.com/irie-people/irie/internal/sleep"
)

const sleepUsage = "usage: " + brand.Slug + " ctl sleep [--json] | " + brand.Slug + " ctl sleep --turn NAME -- COMMAND [ARG...]"

const sleepHelp = `  ` + brand.Slug + ` ctl sleep [--json]                the arch agents' sleep: once a night,
                                         in the trod bot's hours while you are
                                         away, each gets better at his job on
                                         this computer's local models, at no
                                         tokens; what each did his last night
  ` + brand.Slug + ` ctl sleep --turn NAME -- COMMAND  run COMMAND as night job NAME, for a
                                         timer: once a night, in their sleep,
                                         once the arch agents slept, and in
                                         its turn on the machine; asked to
                                         stop when the night ends or you come
                                         back; exit 75 says not yet, and it
                                         runs again at the next try
`

// sleepGrace is how long a night job has to save its work and end once
// it is asked to stop, before it is killed, and sleepLook how often the
// core is asked whether the arch agents still sleep while it runs.
var (
	sleepGrace = time.Minute
	sleepLook  = time.Minute
)

// ctlSleep is the arch agents' sleep (DESIGN §4.11): whether they sleep
// now and the night's hours, the night job that has the machine's turn,
// and what each arch agent and night job did his last night.
//
// --turn NAME runs COMMAND as the night job NAME, such as Mikael's
// training, from a timer that tries it often: once a night, only while
// the arch agents sleep and once each of them has slept (they sleep
// first), and only in its turn, so two night jobs never load models at
// once. It says why and does nothing otherwise. The job
// learns when the night ends from IRIE_SLEEP_UNTIL; it is asked to stop
// (SIGTERM, to its process group) then, or once the user comes back to
// the computer, and is killed a minute later. A job that exits 75
// (sleep.NotYet) has not had its night, and runs again at its next try.
func ctlSleep(args []string) error {
	fs := flag.NewFlagSet("ctl sleep", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the report as JSON")
	turn := fs.String("turn", "", "run COMMAND as the night job of this name, once a night, in the arch agents' sleep and in its turn")
	if err := fs.Parse(args); err != nil {
		return err
	}
	argv := fs.Args()
	if (*turn == "") != (len(argv) == 0) || *turn != "" && *asJSON {
		return errors.New(sleepUsage)
	}
	sock, err := socket()
	if err != nil {
		return err
	}
	read := func() (*ipc.ArchSleep, error) {
		var r ipc.ArchResult
		if err := ipc.Call(sock, 20*time.Second, ipc.OpArch, nil, &r); err != nil {
			return nil, err
		}
		if r.Sleep == nil {
			return nil, errors.New("this core says nothing of the arch agents' sleep: it is older than this " + brand.Slug)
		}
		return r.Sleep, nil
	}
	s, err := read()
	if err != nil {
		return err
	}
	if *turn == "" {
		if *asJSON {
			return json.NewEncoder(os.Stdout).Encode(s)
		}
		printSleep(os.Stdout, *s, time.Now())
		return nil
	}
	p, err := paths.FromEnv()
	if err != nil {
		return err
	}
	return sleepTurn(os.Stdout, sleep.Dir(p.State), *turn, argv, s, read)
}

// sleepTurn runs argv as the night job name, as ctlSleep says, with s the
// sleep as it stands and read for how it stands later.
//
// An arch agent may be a night job under his own name (the owner,
// 2026-12-11: sleep-train the arch agents with LoRA, as of the other named
// agents). The core gives each of them his night through here, as it does
// the other named agents; the built-in sleep any of them has — Gabriel's
// tuning, Raffi's lessons, Ragu's council — is the core's own and runs
// apart from this, so the two never take one another's turn.
func sleepTurn(w io.Writer, dir, name string, argv []string, s *ipc.ArchSleep, read func() (*ipc.ArchSleep, error)) error {
	if err := sleep.CheckName(name); err != nil {
		return err
	}
	now := time.Now()
	if !s.Asleep {
		fmt.Fprintf(w, "%s waits for the arch agents' sleep: %s.\n", name, awakeWhy(*s, now))
		return nil
	}
	if last, ok := sleep.Last(dir, name); ok && last.Spent(s.Night) {
		fmt.Fprintf(w, "%s slept tonight already: %s.\n", name, last.Note())
		return nil
	}
	if ahead := sleepAhead(s.Ahead(name, false)); ahead != "" {
		fmt.Fprintf(w, "%s waits for %s.\n", name, ahead)
		return nil
	}
	release, err := sleep.Take(dir, name, now)
	if errors.Is(err, sleep.ErrBusy) {
		fmt.Fprintf(w, "%s waits its turn: %v.\n", name, err)
		return nil
	}
	if err != nil {
		return err
	}
	defer release()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), brand.Env("SLEEP_UNTIL")+"="+s.Until.Format(time.RFC3339), brand.Env("SLEEP_NIGHT")+"="+s.Night.Format(time.RFC3339))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	rec := sleep.Record{Name: name, Night: s.Night, Started: now, PID: cmd.Process.Pid}
	if err := sleep.Save(dir, rec); err != nil {
		fmt.Fprintf(w, "%s: its record: %v\n", name, err)
	}
	fmt.Fprintf(w, "%s sleeps, until %s at the latest.\n", name, s.Until.Format("15:04"))
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigs)
	look := time.NewTicker(sleepLook)
	defer look.Stop()
	end := time.NewTimer(time.Until(s.Until))
	defer end.Stop()
	var kill <-chan time.Time
	stop := func(why string) {
		if rec.Stopped != "" {
			return
		}
		rec.Stopped = why
		syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		kill = time.After(sleepGrace)
	}
	for {
		select {
		case err := <-done:
			rec.Ended = time.Now()
			var ee *exec.ExitError
			switch {
			case errors.As(err, &ee):
				rec.Exit = ee.ExitCode()
			case err != nil:
				rec.Exit = -1
			}
			if err := sleep.Save(dir, rec); err != nil {
				fmt.Fprintf(w, "%s: its record: %v\n", name, err)
			}
			if rec.Exit != 0 && rec.Exit != sleep.NotYet && rec.Stopped == "" {
				return fmt.Errorf("%s: %s", name, rec.Note())
			}
			fmt.Fprintf(w, "%s: %s.\n", name, rec.Note())
			return nil
		case <-end.C:
			stop("the night's hours ended")
		case <-look.C:
			if now, err := read(); err == nil && !now.Asleep && rec.Stopped == "" {
				rec.Back = time.Now().Before(s.Until) // its night is not spent: it sleeps again once they are away
				stop("you came back to the computer")
			}
		case sig := <-sigs:
			stop("asked to stop (" + sig.String() + ")")
		case <-kill:
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
	}
}

// sleepAhead names the sleepers before a night job in the night's order
// whose nights may begin, whom it waits for (ipc.ArchSleep.Ahead), and
// says they sleep before it; "" for none.
func sleepAhead(ahead []ipc.Sleeper) string {
	var who []string
	for _, x := range ahead {
		who = append(who, council.Seat(x.Name))
	}
	switch len(who) {
	case 0:
		return ""
	case 1:
		return who[0] + ", who sleeps before it tonight"
	}
	return strings.Join(who[:len(who)-1], ", ") + " and " + who[len(who)-1] + ", who sleep before it tonight"
}

// awakeWhy says why the arch agents are awake now, and when they sleep
// next.
func awakeWhy(s ipc.ArchSleep, now time.Time) string {
	if now.Before(s.Until) && !now.Before(s.Night) {
		if s.Idle != "" {
			return fmt.Sprintf("you were at the computer %s ago, and they wait until you have been away %s", s.Idle, s.Away)
		}
		return "you are at the computer"
	}
	return fmt.Sprintf("they sleep next from %s%s", s.Night.AddDate(0, 0, 1).Format("15:04"), awayWhen(s))
}

// awayWhen says how long the user must be away before the arch agents
// sleep: with trod.away 0, the report names no time, and they sleep at
// the night's start whether the user is at the computer or not.
func awayWhen(s ipc.ArchSleep) string {
	if s.Away == "" {
		return ", whether you are at the computer or not"
	}
	return ", once you have been away " + s.Away
}

// printSleep writes the arch agents' sleep in plain words.
func printSleep(w io.Writer, s ipc.ArchSleep, now time.Time) {
	fmt.Fprintf(w, "The arch agents sleep from %s to %s%s, on this computer and its local models, at no tokens.\n",
		s.Night.Format("15:04"), s.Until.Format("15:04"), awayWhen(s))
	if s.Asleep {
		fmt.Fprintf(w, "They sleep now, until %s.\n", s.Until.Format("15:04"))
	} else {
		fmt.Fprintf(w, "They are awake: %s.\n", awakeWhy(s, now))
	}
	if s.Model != "" {
		fmt.Fprintf(w, "Their local model: %s.\n", s.Model)
	}
	if len(s.Order) > 0 {
		who := make([]string, len(s.Order))
		for i, n := range s.Order {
			who[i] = council.Seat(n)
		}
		fmt.Fprintf(w, "The nights' order: %s, then the rest, the arch agents first.\n", strings.Join(who, ", "))
	}
	if t := s.Turn; t != nil {
		fmt.Fprintf(w, "%s has the machine's turn, since %s.\n", t.Name, t.Since.Format("15:04"))
	}
	for _, x := range s.Sleepers {
		who := council.Seat(x.Name)
		if x.Job {
			who = x.Name + " (night job)"
		}
		when := "no night yet"
		if !x.Night.IsZero() {
			when = "last slept " + x.Night.Format("2 Jan")
		}
		line := "- " + who + ": " + when
		if x.Note != "" {
			line += ": " + x.Note
		}
		fmt.Fprintln(w, line)
	}
}

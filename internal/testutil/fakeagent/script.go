package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// step is one step of a script.
type step struct {
	kind string        // prompt, tool, test, permission, stop, stopfail, sub, sleep, exit, status, kids, strays, write, commit, box
	arg  string        // the tool name, error, subagent id, cost, file, how a test run goes (pass, fail), how a stop goes (bg, ask, passes), or where box's cursor waits (away)
	d    time.Duration // sleep
	n    int           // exit code
	sub  []step        // the steps run inside a subagent
}

var (
	fileName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	toolName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	agentID  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	errName  = regexp.MustCompile(`^[a-z_]+$`)
)

// parseScript reads a comma-separated step script. Inside sub:<id>:<steps>
// the steps are joined by "+" and may only be tool, ask, permission and
// sleep steps.
func parseScript(s string) ([]step, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("empty script")
	}
	var out []step
	for _, item := range strings.Split(s, ",") {
		st, err := parseStep(strings.TrimSpace(item), false)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, nil
}

func parseStep(item string, inSub bool) (step, error) {
	name, arg, hasArg := strings.Cut(item, ":")
	bad := func() (step, error) { return step{}, fmt.Errorf("bad step %q", item) }
	switch name {
	case "prompt", "commit":
		if hasArg || inSub {
			return bad()
		}
		return step{kind: name}, nil
	case "box":
		if hasArg && arg != "away" || inSub {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "stop":
		if inSub || hasArg && arg != "bg" && arg != "ask" && arg != "asks" && arg != "turn" && arg != "passes" && arg != "faster" && arg != "same" {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "test":
		if arg != "pass" && arg != "fail" {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "ab":
		if arg != "faster" && arg != "slower" && arg != "even" && arg != "differs" {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "limit":
		if !hasArg || inSub || !fileName.MatchString(arg) {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "write":
		if !fileName.MatchString(arg) || arg == "." || arg == ".." || inSub {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "ask":
		if hasArg {
			return bad()
		}
		return step{kind: "tool", arg: "AskUserQuestion"}, nil
	case "permission":
		if hasArg {
			return bad()
		}
		return step{kind: name}, nil
	case "tool":
		if !toolName.MatchString(arg) {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "stopfail":
		if !errName.MatchString(arg) || inSub {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "sleep":
		d, err := time.ParseDuration(arg)
		if err != nil || d < 0 {
			return bad()
		}
		return step{kind: name, d: d}, nil
	case "exit":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 || n > 255 || inSub {
			return bad()
		}
		return step{kind: name, n: n}, nil
	case "kids", "strays":
		if hasArg || inSub {
			return bad()
		}
		return step{kind: name}, nil
	case "status":
		if f, err := strconv.ParseFloat(arg, 64); err != nil || f < 0 || inSub {
			return bad()
		}
		return step{kind: name, arg: arg}, nil
	case "sub":
		id, steps, ok := strings.Cut(arg, ":")
		if !ok || !agentID.MatchString(id) || inSub || steps == "" {
			return bad()
		}
		st := step{kind: name, arg: id}
		for _, inner := range strings.Split(steps, "+") {
			s, err := parseStep(strings.TrimSpace(inner), true)
			if err != nil {
				return bad()
			}
			st.sub = append(st.sub, s)
		}
		return st, nil
	}
	return bad()
}

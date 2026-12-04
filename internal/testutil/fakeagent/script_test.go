package main

import (
	"reflect"
	"testing"
	"time"
)

func TestParseScript(t *testing.T) {
	got, err := parseScript("prompt, tool:Bash,ask,permission,sub:a1b2c3:tool:Read+ask+sleep:10ms,stopfail:rate_limit,limit:fable,sleep:1s,stop,write:notes.md,commit,stop:bg,stop:ask,test:pass,test:fail,stop:passes,box,box:away,kids,strays,exit:3")
	if err != nil {
		t.Fatal(err)
	}
	want := []step{
		{kind: "prompt"},
		{kind: "tool", arg: "Bash"},
		{kind: "tool", arg: "AskUserQuestion"},
		{kind: "permission"},
		{kind: "sub", arg: "a1b2c3", sub: []step{{kind: "tool", arg: "Read"}, {kind: "tool", arg: "AskUserQuestion"}, {kind: "sleep", d: 10 * time.Millisecond}}},
		{kind: "stopfail", arg: "rate_limit"},
		{kind: "limit", arg: "fable"},
		{kind: "sleep", d: time.Second},
		{kind: "stop"},
		{kind: "write", arg: "notes.md"},
		{kind: "commit"},
		{kind: "stop", arg: "bg"},
		{kind: "stop", arg: "ask"},
		{kind: "test", arg: "pass"},
		{kind: "test", arg: "fail"},
		{kind: "stop", arg: "passes"},
		{kind: "box"},
		{kind: "box", arg: "away"},
		{kind: "kids"},
		{kind: "strays"},
		{kind: "exit", n: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestParseScriptRefusesWhatIsNotAScript(t *testing.T) {
	for _, s := range []string{
		"", "describe this repo in one paragraph", "say hello", "keep running", "prompt,", "tool:", "tool:a b",
		"sleep:soon", "exit:x", "exit:300", "stopfail:", "sub:a1", "sub:a1:prompt", "sub:a1:sub:a2:tool:Bash",
		"sub:a1:stop", "sub:a1:exit:1", "prompt:now", "stop:now", "write:", "write:../x", "write:a/b", "commit:all", "sub:a1:write:x", "test", "test:maybe", "box:on", "box:", "sub:a1:box", "limit", "limit:", "limit:a b", "sub:a1:limit:fable",
		"kids:2", "sub:a1:kids", "strays:now", "sub:a1:strays",
	} {
		if steps, err := parseScript(s); err == nil {
			t.Errorf("%q parsed as %+v", s, steps)
		}
	}
}

func TestMatchers(t *testing.T) {
	for _, c := range []struct {
		matcher, value string
		want           bool
	}{
		{"", "Bash", true}, {"*", "Bash", true},
		{"Bash", "Bash", true}, {"Bash", "BashOutput", false},
		{"Edit|Write", "Write", true}, {"Edit, Write", "Edit", true}, {"Edit|Write", "Read", false},
		{"^Notebook", "NotebookEdit", true}, {"mcp__.*", "mcp__tracker__create", true}, {"mcp__.*", "Bash", false},
	} {
		if got := matches(c.matcher, c.value); got != c.want {
			t.Errorf("matches(%q, %q) = %v", c.matcher, c.value, got)
		}
	}
}

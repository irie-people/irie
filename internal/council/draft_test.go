package council

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/irie-people/irie/internal/brand"
	"github.com/irie-people/irie/internal/localmodel"
)

// chatServer answers each chat with the next of its replies, and keeps
// the messages of each.
type chatServer struct {
	mu      sync.Mutex
	replies []string
	asked   [][]localmodel.ChatMessage
	format  []json.RawMessage
}

func (f *chatServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/chat" {
		http.NotFound(w, r)
		return
	}
	var a struct {
		Messages []localmodel.ChatMessage
		Format   json.RawMessage
	}
	json.NewDecoder(r.Body).Decode(&a)
	f.mu.Lock()
	f.asked = append(f.asked, a.Messages)
	f.format = append(f.format, a.Format)
	reply := f.replies[min(len(f.asked), len(f.replies))-1]
	f.mu.Unlock()
	b, _ := json.Marshal(map[string]any{"message": map[string]string{"role": "assistant", "content": reply}, "done": true})
	fmt.Fprintf(w, "%s\n", b)
}

// modelAnswer is a model's answer of summary and plans, as JSON.
func modelAnswer(summary string, plans ...Plan) string {
	b, _ := json.Marshal(map[string]any{"summary": summary, "plans": plans})
	return string(b)
}

func TestALocalCouncilReadsTheTallyAndTheFoldersItMayName(t *testing.T) {
	p := LocalPrompt(tally(), "2026-11-21", 3, []string{"~/irie", "~/notes"})
	for _, want := range []string{"Hold the council of 2026-11-21.", "the 7 days from 2026-11-14 to 2026-11-21", "Bring at most 3 plans.", "\n- ~/irie\n- ~/notes\n", "never orders", "\n# " + brand.Raguel + "'s tally, "} {
		if !strings.Contains(p, want) {
			t.Errorf("no %q in the prompt:\n%s", want, p)
		}
	}
	// It is told each field of a plan, by the name the core reads, and
	// the schema holds the model to them.
	var schema struct {
		Properties struct {
			Plans struct {
				Items struct {
					Required []string `json:"required"`
				} `json:"items"`
			} `json:"plans"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(draftSchema, &schema); err != nil {
		t.Fatal(err)
	}
	pt := reflect.TypeOf(Plan{})
	var fields []string
	for i := range pt.NumField() {
		f := pt.Field(i)
		if f.Name == "Said" {
			break // the rest is the core's to keep
		}
		if f.Name == "N" {
			continue // the core numbers the plans
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		fields = append(fields, name)
		if !strings.Contains(localInstructions, "- "+name+":") {
			t.Errorf("the instructions do not say what a plan's %s is", name)
		}
	}
	if !reflect.DeepEqual(fields, schema.Properties.Plans.Items.Required) {
		t.Errorf("the schema requires %v, the plan has %v", schema.Properties.Plans.Items.Required, fields)
	}
	for _, s := range Seats {
		if !strings.Contains(localInstructions, "- "+s+",") {
			t.Errorf("the instructions do not give %s's seat", s)
		}
	}
	if strings.Contains(localInstructions, "$") {
		t.Errorf("a name was not filled in: %s", localInstructions)
	}
}

func TestADraftKeepsThePlansThatPass(t *testing.T) {
	good := plan()
	good.Where = "~/irie"
	second := good
	second.Title, second.Seat = "Fewer failed test runs", "raphael"
	badSeat := good
	badSeat.Title, badSeat.Seat = "A plan with no seat", "nobody"
	elsewhere := good
	elsewhere.Title, elsewhere.Where = "A plan for a folder not listed", "/etc"
	again := good
	again.Title = "ONE CALL FOR A GREP AND ITS READ"
	third := good
	third.Title = "One more than asked for"
	f := &chatServer{replies: []string{modelAnswer("  A calm week.  ", good, badSeat, elsewhere, again, second, third)}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	m := localmodel.ChatModel{URL: srv.URL, Name: "qwen3:4b"}
	summary, plans, err := Draft(context.Background(), m, tally(), "2026-11-21", 2, []string{"~/irie"})
	if err != nil {
		t.Fatal(err)
	}
	if summary != "A calm week." || len(plans) != 2 || plans[0].Title != good.Title || plans[1].Title != second.Title || plans[0].N != 0 {
		t.Errorf("the draft: %q, %+v", summary, plans)
	}
	if len(f.asked) != 1 || f.asked[0][0].Role != "system" || !strings.Contains(f.asked[0][0].Content, "You are "+brand.Raguel) || !strings.Contains(string(f.format[0]), `"plans"`) {
		t.Errorf("the model was asked: %+v, format %s", f.asked, f.format)
	}
}

func TestADraftWithNoPlanToUseIsAskedForAgain(t *testing.T) {
	bad := plan()
	bad.Where = "/somewhere/else"
	good := plan()
	good.Where = "~/irie"
	f := &chatServer{replies: []string{modelAnswer("A week.", bad), modelAnswer("A week.", good)}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	m := localmodel.ChatModel{URL: srv.URL, Name: "qwen3:4b"}
	_, plans, err := Draft(context.Background(), m, tally(), "2026-11-21", 5, []string{"~/irie"})
	if err != nil || len(plans) != 1 {
		t.Fatalf("the draft: %+v, %v", plans, err)
	}
	if n := len(f.asked); n != 2 || !strings.Contains(f.asked[1][3].Content, `plan 1: where "/somewhere/else": must be one of the folders listed`) {
		t.Errorf("asked again %d times: %+v", n-1, f.asked)
	}
	// Twice wrong is a failure that says why.
	f2 := &chatServer{replies: []string{"no JSON here"}}
	srv2 := httptest.NewServer(f2)
	defer srv2.Close()
	if _, _, err := Draft(context.Background(), localmodel.ChatModel{URL: srv2.URL, Name: "qwen3:4b"}, tally(), "2026-11-21", 5, []string{"~/irie"}); err == nil || !strings.Contains(err.Error(), "qwen3:4b: it is not a JSON object") || len(f2.asked) != 2 {
		t.Errorf("a draft that never reads: %v after %d asks", err, len(f2.asked))
	}
}

func TestADraftMayBringNoPlanButNeedsASummary(t *testing.T) {
	f := &chatServer{replies: []string{`<think>Nothing stands out.</think>{"summary":"Nothing worth your time this week.","plans":[]}`}}
	srv := httptest.NewServer(f)
	defer srv.Close()
	m := localmodel.ChatModel{URL: srv.URL, Name: "qwen3:4b"}
	summary, plans, err := Draft(context.Background(), m, tally(), "2026-11-21", 5, []string{"~/irie"})
	if err != nil || summary != "Nothing worth your time this week." || len(plans) != 0 {
		t.Errorf("a draft with no plan: %q, %+v, %v", summary, plans, err)
	}
	if _, _, err := parseDraft(`{"summary":" ","plans":[]}`, 5, []string{"~/irie"}); err == nil || !strings.Contains(err.Error(), "summary is empty") {
		t.Errorf("no summary: %v", err)
	}
	// With no folder to name, no model is asked.
	if _, _, err := Draft(context.Background(), m, tally(), "2026-11-21", 5, nil); !errors.Is(err, ErrNoFolder) || len(f.asked) != 1 {
		t.Errorf("no folder: %v after %d asks", err, len(f.asked))
	}
}

package council

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/irie-people/irie/internal/brand"
)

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
	if err := json.Unmarshal(DraftSchema, &schema); err != nil {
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
		if !strings.Contains(LocalInstructions, "- "+name+":") {
			t.Errorf("the instructions do not say what a plan's %s is", name)
		}
	}
	if !reflect.DeepEqual(fields, schema.Properties.Plans.Items.Required) {
		t.Errorf("the schema requires %v, the plan has %v", schema.Properties.Plans.Items.Required, fields)
	}
	for _, s := range Seats {
		if !strings.Contains(LocalInstructions, "- "+s+",") {
			t.Errorf("the instructions do not give %s's seat", s)
		}
	}
	if strings.Contains(LocalInstructions, "$") {
		t.Errorf("a name was not filled in: %s", LocalInstructions)
	}
}

func TestADraftNeedsASummaryAndPlansThatPass(t *testing.T) {
	if _, _, err := ParseDraft(`{"summary":" ","plans":[]}`, 5, []string{"~/irie"}); err == nil || !strings.Contains(err.Error(), "summary is empty") {
		t.Errorf("no summary: %v", err)
	}
	for reply, want := range map[string]string{"no JSON here": "it is not a JSON object", `{"summary": 3}`: "its JSON does not read"} {
		if _, _, err := ParseDraft(reply, 5, []string{"~/irie"}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", reply, err)
		}
	}
}

func TestADraftKeepsOnlyThePlansThatPass(t *testing.T) {
	answer := func(plans ...Plan) string {
		b, _ := json.Marshal(map[string]any{"summary": "  A calm week.  ", "plans": plans})
		return string(b)
	}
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
	summary, plans, err := ParseDraft("Here it is: "+answer(good, badSeat, elsewhere, again, second, third), 2, []string{"~/irie"})
	if err != nil || summary != "A calm week." || len(plans) != 2 || plans[0].Title != good.Title || plans[1].Title != second.Title {
		t.Errorf("the draft: %q, %+v, %v", summary, plans, err)
	}
	// With plans and none that passes, it says what to fix in each.
	_, _, err = ParseDraft(answer(badSeat, elsewhere), 2, []string{"~/irie"})
	if err == nil || !strings.Contains(err.Error(), `plan 1: seat "nobody"`) || !strings.Contains(err.Error(), `plan 2: where "/etc": must be one of the folders listed`) {
		t.Errorf("none passes: %v", err)
	}
}

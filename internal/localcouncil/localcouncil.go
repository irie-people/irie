// Package localcouncil holds Raguel's council with a local model on this
// computer, in one call and with no session (arch.raguel.local, DESIGN
// §4.11): package council says what the model is asked and reads its
// answer, and this package makes the call, apart from council so that
// what links council's types, the wire among them, never links a model.
package localcouncil

import (
	"context"
	"fmt"

	"github.com/irie-people/irie/internal/council"
	"github.com/irie-people/irie/internal/localmodel"
)

// Draft holds a council with the local model m in one call: m reads only
// the tally t and answers with its summary and at most most plans, each
// checked as a session's plan is (council.Check) and naming one of folders as its
// where. A plan that fails a check is left out; an answer with neither a
// plan nor a summary is asked for once more, with what to fix, since a
// small model often gets it right the second time. m runs on this
// computer (localmodel.FindChatModel never picks a cloud model), so a
// council costs no tokens. The caller bounds how long it may take with
// ctx, numbers the plans and checks their folders.
func Draft(ctx context.Context, m localmodel.ChatModel, t council.Tally, date string, most int, folders []string) (summary string, plans []council.Plan, err error) {
	if len(folders) == 0 {
		return "", nil, council.ErrNoFolder
	}
	opt := localmodel.ChatOptions{Temperature: 0.2, Context: council.Context, Keep: "1m", Schema: council.DraftSchema}
	if m.Thinks() {
		off := false
		opt.Think = &off
	}
	o := localmodel.Ollama{URL: m.URL}
	msgs := []localmodel.ChatMessage{{Role: "system", Content: council.LocalInstructions}, {Role: "user", Content: council.LocalPrompt(t, date, most, folders)}}
	for try := 0; try < 2; try++ {
		var reply string
		if reply, err = o.Chat(ctx, m.Name, msgs, opt, nil); err != nil {
			return "", nil, fmt.Errorf("%s: %w", m.Name, err)
		}
		if summary, plans, err = council.ParseDraft(localmodel.StripThinking(reply), most, folders); err == nil {
			return summary, plans, nil
		}
		msgs = append(msgs,
			localmodel.ChatMessage{Role: "assistant", Content: reply},
			localmodel.ChatMessage{Role: "user", Content: "That answer can't be used: " + err.Error() + ". Answer again, with that fixed."})
	}
	return "", nil, fmt.Errorf("%s: %w", m.Name, err)
}

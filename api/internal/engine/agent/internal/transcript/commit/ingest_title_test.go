package commit_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

func TestIngestTitle_IsThePromptsFirstLine(
	t *testing.T,
) {
	long := "a very long first line that runs well past the sixty characters a title may hold"
	for name, tc := range map[string]struct {
		Prompt string
		want   string
	}{
		"the first line":            {"\n  \n first \nsecond", "first"},
		"a line past the bound":     {long, "a very long first line that runs well past the sixty charact…"},
		"a line within the bound":   {"short", "short"},
		"a multi-byte line is kept": {"héllo wörld", "héllo wörld"},
		"a heading loses its mark":  {"# md tools\n\nbody", "md tools"},
		"a deeper heading too":      {"### deep", "deep"},
		"a mention is its name":     {"go on from [Ledger](chats/t2)", "go on from Ledger"},
		"a number sign stays":       {"#123 is broken", "#123 is broken"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := NewIngestFixture(t)

			f.DispatchOn(t, model.ChannelHooks, canonical.Event{Kind: canonical.HookUserPrompt, Message: tc.Prompt})

			assert.Equal(t, []string{tc.want}, f.Titles.Titles)
		})
	}
}

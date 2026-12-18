package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func TestIngestTitle_IsThePromptsFirstLine(
	t *testing.T,
) {
	long := "a very long first line that runs well past the sixty characters a title may hold"
	for name, tc := range map[string]struct {
		prompt string
		want   string
	}{
		"the first line":            {"\n  \n first \nsecond", "first"},
		"a line past the bound":     {long, "a very long first line that runs well past the sixty charact…"},
		"a line within the bound":   {"short", "short"},
		"a multi-byte line is kept": {"héllo wörld", "héllo wörld"},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			f := newIngestFixture(t)

			f.dispatchOn(t, session.ChannelHooks, canonical.Event{Kind: hook.UserPrompt, Message: tc.prompt})

			assert.Equal(t, []string{tc.want}, f.titles.titles)
		})
	}
}

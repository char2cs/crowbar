package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
)

func TestPrompt_RunsTheCommandItWasSentAs(t *testing.T) {
	cases := map[string]struct {
		prompt prompt.Prompt
		runs   bool
	}{
		"the command":            {prompt.Prompt{Text: "/shrink"}, true},
		"with arguments":         {prompt.Prompt{Text: " /shrink keep the tests"}, true},
		"arguments on new lines": {prompt.Prompt{Text: "/shrink\nkeep the tests"}, true},
		"what was dispatched":    {prompt.Prompt{Text: "shrink", Dispatch: "/shrink"}, true},
		"an escaped dispatch":    {prompt.Prompt{Text: "/shrink", Dispatch: "\\/shrink"}, false},
		"a longer command":       {prompt.Prompt{Text: "/shrinkwrap"}, false},
		"words about it":         {prompt.Prompt{Text: "why did /shrink run?"}, false},
	}
	for name, c := range cases {
		assert.Equal(t, c.runs, c.prompt.Runs("/shrink"), name)
	}
	assert.False(t, prompt.Prompt{Text: "hello"}.Runs(""), "no command declared, nothing runs it")
}

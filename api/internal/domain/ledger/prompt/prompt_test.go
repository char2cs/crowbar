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

func TestPrompt_MentionsOnlyWhatAPersonSaidToTheAgent(t *testing.T) {
	const text = "see [Ledger](chats/t2)"
	cases := map[string]struct {
		prompt    prompt.Prompt
		mentioned bool
	}{
		"on its way":              {prompt.Prompt{Text: text, Person: true, Status: prompt.StatusPending}, true},
		"delivered":               {prompt.Prompt{Text: text, Person: true, Status: prompt.StatusDelivered}, true},
		"taken into a turn":       {prompt.Prompt{Text: text, Person: true, Status: prompt.StatusSettled, Consumed: true}, true},
		"never reached it":        {prompt.Prompt{Text: text, Person: true, Status: prompt.StatusSettled}, false},
		"not a person's":          {prompt.Prompt{Text: text, Status: prompt.StatusDelivered}, false},
		"another thread is meant": {prompt.Prompt{Text: "see [Ledger](chats/t3)", Person: true, Status: prompt.StatusDelivered}, false},
	}
	for name, c := range cases {
		assert.Equal(t, c.mentioned, c.prompt.Mentions("t2"), name)
	}
}

func TestPrompt_FailedOnlyWhenTheAgentNeverGotIt(t *testing.T) {
	cases := map[string]struct {
		prompt prompt.Prompt
		failed bool
	}{
		"on its way":        {prompt.Prompt{Status: prompt.StatusPending}, false},
		"never started":     {prompt.Prompt{Status: prompt.StatusSettled, Reason: prompt.ReasonNotStarted}, true},
		"taken into a turn": {prompt.Prompt{Status: prompt.StatusSettled, Reason: prompt.ReasonJoinedTurn, Consumed: true}, false},
		"taken back":        {prompt.Prompt{Status: prompt.StatusSettled, Reason: prompt.ReasonRetracted}, false},
		"stopped":           {prompt.Prompt{Status: prompt.StatusSettled, Reason: "stopped"}, false},
	}
	for name, c := range cases {
		assert.Equal(t, c.failed, c.prompt.Failed(), name)
	}
}

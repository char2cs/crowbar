package prompt_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

var errTyping = errors.New("pty closed")

type typedCase struct {
	name      string
	answerID  string
	cleared   bool
	stopped   bool
	failing   bool
	wantErr   error
	wantTyped []string
}

func (tc typedCase) check(
	t *testing.T,
) {
	w := newTermWorld(t)
	w.showTrust()
	w.sweep()
	live := thread.NewLiveTable[struct{}]()
	require.NoError(t, live.Add(w.runner(termSession)))
	term := &terminalFake{}
	answers := prompt.NewTermwaitAnswer(w.wait, live, term)
	tc.arrange(w, live, term)

	err := answers.Answer(t.Context(), threadID, tc.answerID)

	require.ErrorIs(t, err, tc.wantErr)
	assert.Equal(t, tc.wantTyped, term.writes)
}

func (tc typedCase) arrange(
	w *termWorld,
	live *thread.LiveTable[struct{}],
	term *terminalFake,
) {
	if tc.cleared {
		w.showIdle()
		w.sweep()
	}
	if tc.stopped {
		live.Remove(runnerOne)
	}
	if tc.failing {
		term.err = errTyping
	}
}

func TestTermwaitAnswerTypesTheKeysOfTheChosenAnswer(t *testing.T) {
	cases := []typedCase{
		{name: "a known answer", answerID: "yes", wantTyped: []string{yesKeys}},
		{name: "an answer the prompt does not have", answerID: "maybe", wantErr: prompt.ErrNoSuchAnswer},
		{name: "a prompt that cleared", answerID: "yes", cleared: true, wantErr: prompt.ErrNoPromptWaiting},
		{name: "a provider that stopped", answerID: "yes", stopped: true, wantErr: prompt.ErrProviderGone},
		{name: "a terminal that fails", answerID: "yes", failing: true, wantErr: errTyping, wantTyped: []string{yesKeys}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

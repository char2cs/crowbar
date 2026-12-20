package termwait_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
)

var errTyping = errors.New("pty closed")

type fakeTerminal struct {
	port.Terminal
	writes []string
	err    error
}

func (f *fakeTerminal) Write(
	_ context.Context,
	_ string,
	data []byte,
) error {
	f.writes = append(f.writes, string(data))
	return f.err
}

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
	live := map[string]model.Runner{threadID: w.runner(termSession)}
	term := &fakeTerminal{}
	answers := termwait.NewAnswerer(w.wait, func(id string) (
		model.Runner,
		bool,
	) {
		runner, ok := live[id]
		return runner, ok
	}, term)
	tc.arrange(w, live, term)

	err := answers.Answer(t.Context(), threadID, tc.answerID)

	require.ErrorIs(t, err, tc.wantErr)
	assert.Equal(t, tc.wantTyped, term.writes)
}

func (tc typedCase) arrange(
	w *termWorld,
	live map[string]model.Runner,
	term *fakeTerminal,
) {
	if tc.cleared {
		w.showIdle()
		w.sweep()
	}
	if tc.stopped {
		delete(live, threadID)
	}
	if tc.failing {
		term.err = errTyping
	}
}

func TestTermwaitAnswerTypesTheKeysOfTheChosenAnswer(t *testing.T) {
	cases := []typedCase{
		{name: "a known answer", answerID: "yes", wantTyped: []string{yesKeys}},
		{name: "an answer the prompt does not have", answerID: "maybe", wantErr: termwait.ErrNoSuchAnswer},
		{name: "a prompt that cleared", answerID: "yes", cleared: true, wantErr: termwait.ErrNoPromptWaiting},
		{name: "a provider that stopped", answerID: "yes", stopped: true, wantErr: termwait.ErrProviderGone},
		{name: "a terminal that fails", answerID: "yes", failing: true, wantErr: errTyping, wantTyped: []string{yesKeys}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

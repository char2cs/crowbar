package termanswer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

const (
	threadID = "t1"
	session  = "pty-9"
	yesKeys  = "1\r"
)

var errTyping = errors.New("pty closed")

type fakeTerminal struct {
	terminalport.Host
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

type fakeWaits struct {
	wait terminal.Wait
}

func (f fakeWaits) Wait(
	string,
) terminal.Wait {
	return f.wait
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
	waiting := terminal.Wait{Waiting: true, Kind: terminal.WaitTrust, Answers: []terminal.Answer{
		{ID: "yes", Label: "Yes", Keys: yesKeys},
		{ID: "no", Label: "No", Keys: "2\r"},
	}}
	if tc.cleared {
		waiting = terminal.Wait{}
	}
	term := &fakeTerminal{}
	if tc.failing {
		term.err = errTyping
	}
	answers := termanswer.NewAnswerer(fakeWaits{wait: waiting}, func(string) (
		model.Runner,
		bool,
	) {
		return model.Runner{ID: "r1", TerminalSession: session}, !tc.stopped
	}, term)

	err := answers.Answer(t.Context(), threadID, tc.answerID)

	require.ErrorIs(t, err, tc.wantErr)
	assert.Equal(t, tc.wantTyped, term.writes)
}

func TestAnswerTypesTheKeysOfTheChosenAnswer(t *testing.T) {
	cases := []typedCase{
		{name: "a known answer", answerID: "yes", wantTyped: []string{yesKeys}},
		{name: "an answer the prompt does not have", answerID: "maybe", wantErr: termanswer.ErrNoSuchAnswer},
		{name: "a prompt that cleared", answerID: "yes", cleared: true, wantErr: termanswer.ErrNoPromptWaiting},
		{name: "a provider that stopped", answerID: "yes", stopped: true, wantErr: termanswer.ErrProviderGone},
		{name: "a terminal that fails", answerID: "yes", failing: true, wantErr: errTyping, wantTyped: []string{yesKeys}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

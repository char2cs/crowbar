package shell_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

var errDriver = errors.New("driver down")

type sentCall struct {
	op     string
	fields map[string]any
}

type stubCaller struct {
	reply shell.Reply
	err   error
	sent  []sentCall
}

func (s *stubCaller) Call(
	_ context.Context,
	op string,
	fields map[string]any,
) (
	shell.Reply,
	error,
) {
	s.sent = append(s.sent, sentCall{op: op, fields: fields})
	return s.reply, s.err
}

func TestKeysSendChordsAndText(t *testing.T) {
	tests := []struct {
		name string
		act  func(shell.Keys) error
		want sentCall
	}{
		{
			name: "chord",
			act:  func(k shell.Keys) error { return k.Key(context.Background(), "mod+n") },
			want: sentCall{op: "keys", fields: map[string]any{"chord": "mod+n"}},
		},
		{
			name: "text",
			act:  func(k shell.Keys) error { return k.Type(context.Background(), "hello") },
			want: sentCall{op: "type", fields: map[string]any{"text": "hello"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &stubCaller{}
			require.NoError(t, tc.act(shell.NewKeys(driver)))
			require.Equal(t, []sentCall{tc.want}, driver.sent)

			failing := &stubCaller{err: errDriver}
			require.ErrorIs(t, tc.act(shell.NewKeys(failing)), errDriver)
		})
	}
}

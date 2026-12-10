package shell_test

import (
	"context"
	"errors"
	"testing"
	"time"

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
			require.NoError(t, tc.act(shell.NewKeys(driver, time.Millisecond, time.Second)))
			require.Equal(t, []sentCall{tc.want}, driver.sent)

			failing := &stubCaller{err: errDriver}
			require.ErrorIs(t, tc.act(shell.NewKeys(failing, time.Millisecond, time.Second)), errDriver)
		})
	}
}

type pageComingUp struct {
	refusals int
	sent     int
}

func (p *pageComingUp) Call(
	context.Context,
	string,
	map[string]any,
) (
	shell.Reply,
	error,
) {
	p.sent++
	if p.sent <= p.refusals {
		return shell.Reply{}, &shell.RefusedError{Op: "type", Message: "no page is ready to take typed text"}
	}
	return shell.Reply{}, nil
}

func typedAfterRefusals(
	refusals int,
	wait time.Duration,
) (
	sent int,
	err error,
) {
	driver := &pageComingUp{refusals: refusals}
	err = shell.NewKeys(driver, time.Millisecond, wait).Type(context.Background(), "hello")
	return driver.sent, err
}

func TestKeysTypeWaitsForAPageToTakeTheText(t *testing.T) {
	tests := []struct {
		name     string
		refusals int
		wantSent int
	}{
		{name: "page ready at once", refusals: 0, wantSent: 1},
		{name: "page comes up later", refusals: 3, wantSent: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sent, err := typedAfterRefusals(tc.refusals, time.Second)
			require.NoError(t, err)
			require.Equal(t, tc.wantSent, sent)
		})
	}
}

func TestKeysKeyWaitsForAPageToTakeTheChord(t *testing.T) {
	tests := []struct {
		name     string
		refusals int
		wantSent int
	}{
		{name: "page ready at once", refusals: 0, wantSent: 1},
		{name: "page comes up later", refusals: 3, wantSent: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &pageComingUp{refusals: tc.refusals}
			require.NoError(t, shell.NewKeys(driver, time.Millisecond, time.Second).Key(context.Background(), "mod+n"))
			require.Equal(t, tc.wantSent, driver.sent)
		})
	}
}

func TestKeysTypeGivesUpWhenNoPageComesUp(t *testing.T) {
	_, err := typedAfterRefusals(1<<30, 30*time.Millisecond)
	var refused *shell.RefusedError
	require.ErrorAs(t, err, &refused)
}

func TestKeysTypeDoesNotRetryOtherRefusals(t *testing.T) {
	driver := &stubCaller{err: &shell.RefusedError{Op: "type", Message: "window closed"}}
	require.Error(t, shell.NewKeys(driver, time.Millisecond, time.Second).Type(context.Background(), "x"))
	require.Len(t, driver.sent, 1)
}

package input_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/input"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

func TestKeysSendChordsAndText(t *testing.T) {
	tests := []struct {
		name string
		act  func(input.Keys) error
		want double.SentCall
	}{
		{
			name: "chord",
			act:  func(k input.Keys) error { return k.Key(context.Background(), "mod+n") },
			want: double.SentCall{Op: "keys", Fields: map[string]any{"chord": "mod+n"}},
		},
		{
			name: "text",
			act:  func(k input.Keys) error { return k.Type(context.Background(), "hello") },
			want: double.SentCall{Op: "type", Fields: map[string]any{"text": "hello"}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &double.StubCaller{}
			require.NoError(t, tc.act(input.NewKeys(driver, time.Millisecond, time.Second)))
			require.Equal(t, []double.SentCall{tc.want}, driver.Sent)

			failing := &double.StubCaller{Err: double.ErrDriver}
			require.ErrorIs(t, tc.act(input.NewKeys(failing, time.Millisecond, time.Second)), double.ErrDriver)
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
	wire.Reply,
	error,
) {
	p.sent++
	if p.sent <= p.refusals {
		return wire.Reply{}, &wire.RefusedError{Op: "type", Message: "no page is ready to take typed text"}
	}
	return wire.Reply{}, nil
}

func typedAfterRefusals(
	refusals int,
	wait time.Duration,
) (
	sent int,
	err error,
) {
	driver := &pageComingUp{refusals: refusals}
	err = input.NewKeys(driver, time.Millisecond, wait).Type(context.Background(), "hello")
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
			require.NoError(t, input.NewKeys(driver, time.Millisecond, time.Second).Key(context.Background(), "mod+n"))
			require.Equal(t, tc.wantSent, driver.sent)
		})
	}
}

func TestKeysTypeGivesUpWhenNoPageComesUp(t *testing.T) {
	_, err := typedAfterRefusals(1<<30, 30*time.Millisecond)
	var refused *wire.RefusedError
	require.ErrorAs(t, err, &refused)
}

func TestKeysTypeDoesNotRetryOtherRefusals(t *testing.T) {
	driver := &double.StubCaller{Err: &wire.RefusedError{Op: "type", Message: "window closed"}}
	require.Error(t, input.NewKeys(driver, time.Millisecond, time.Second).Type(context.Background(), "x"))
	require.Len(t, driver.Sent, 1)
}

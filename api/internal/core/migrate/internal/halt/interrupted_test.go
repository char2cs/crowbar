package halt

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInterrupted(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	tests := []struct {
		name string
		ctx  context.Context
		err  error
		want bool
	}{
		{name: "no error", ctx: cancelled},
		{name: "a live context", ctx: context.Background(), err: errors.New("boom")},
		{name: "a cancelled context and an unrelated error", ctx: cancelled, err: errors.New("boom")},
		{name: "a cancelled context and its own error", ctx: cancelled, err: cancelled.Err(), want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Interrupted(tc.ctx, tc.err))
		})
	}
}

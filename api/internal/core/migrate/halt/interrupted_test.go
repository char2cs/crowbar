package halt

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInterrupted_ALiveContextIsNeverInterrupted(t *testing.T) {
	assert.False(t, Interrupted(context.Background(), nil))
	assert.False(t, Interrupted(context.Background(), errors.New("boom")))
}

func TestInterrupted_ACancelledContext(t *testing.T) {
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "no error"},
		{name: "an error that does not name the context", err: errors.New("interrupted (9)"), want: true},
		{name: "its own error", err: cancelled.Err(), want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Interrupted(cancelled, tc.err))
		})
	}
}

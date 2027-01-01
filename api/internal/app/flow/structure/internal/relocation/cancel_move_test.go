package relocation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCancelMove_CallsOffWhatWasToFollow(t *testing.T) {
	tests := []struct {
		name    string
		thread  string
		waiting map[string]string
	}{
		{"its sub-thread follows it", "t1", map[string]string{"own": "other"}},
		{"only the sub-thread", "near", map[string]string{"t1": "r1", "own": "other"}},
		{"a thread that does not wait", "other", map[string]string{"t1": "r1", "near": "r1-near", "own": "other"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := familyWorld("/r")

			require.NoError(t, w.mover().CancelMove(t.Context(), tc.thread, "changed my mind"))

			assert.Equal(t, tc.waiting, w.threads.waiting)
		})
	}
}

func TestCancelMove_ReportsWhatFailed(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*moveWorld)
	}{
		{"thread record", func(w *moveWorld) { w.threads.err = errBoom }},
		{"tree", func(w *moveWorld) { w.repo.err = errBoom }},
		{"a move under way", func(w *moveWorld) { w.threads.moving = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := familyWorld("/r")
			tc.breakIt(w)

			require.ErrorIs(t, w.mover().CancelMove(t.Context(), "t1", ""), errBoom)
			assert.Contains(t, w.threads.waiting, "near")
		})
	}
}

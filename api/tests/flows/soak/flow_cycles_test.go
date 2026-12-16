package soak_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCyclesDriveEveryFlowOfTheMix(t *testing.T) {
	tests := []struct {
		name    string
		answers map[string]string
		want    []string
	}{
		{
			name:    "thread",
			answers: map[string]string{"home.thread.get": `{"working":false,"title":"count to ten"}`},
			want:    []string{"home.thread.create", "home.thread.prompt", "home.thread.get", "home.thread.stop", "home.thread.delete"},
		},
		{
			name:    "terminal",
			answers: map[string]string{"home.terminal.create": `{"sessionId":"s1"}`},
			want:    []string{"home.terminal.create", "home.terminal.list", "home.terminal.delete"},
		},
		{
			name:    "tree",
			answers: map[string]string{"home.folder.create": `{"id":"f1"}`},
			want:    []string{"home.folder.create", "home.folder.update", "home.file.tree", "home.folder.delete"},
		},
		{name: "git", want: []string{"git.slot", "decoration.list"}},
		{name: "reconnect"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &scriptedCaller{answers: tt.answers}

			require.NoError(t, runCycle(tt.name)(context.Background(), flowOver(caller)))

			assert.Equal(t, tt.want, caller.seen())
		})
	}
}

func TestCyclesReportFailuresAndStillCleanUp(t *testing.T) {
	tests := []struct {
		name    string
		answers map[string]string
		fails   string
		cleanup string
	}{
		{name: "thread", answers: map[string]string{}, fails: "home.thread.prompt", cleanup: "home.thread.delete"},
		{name: "terminal", answers: map[string]string{"home.terminal.create": `{"sessionId":"s1"}`}, fails: "home.terminal.list", cleanup: "home.terminal.delete"},
		{name: "tree", answers: map[string]string{"home.folder.create": `{"id":"f1"}`}, fails: "home.folder.update", cleanup: "home.folder.delete"},
		{name: "git", answers: map[string]string{}, fails: "git.slot", cleanup: "decoration.list"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := &scriptedCaller{answers: tt.answers, failing: tt.fails}

			err := runCycle(tt.name)(context.Background(), flowOver(caller))

			require.ErrorIs(t, err, errScripted)
			assert.Contains(t, caller.seen(), tt.cleanup)
		})
	}
}

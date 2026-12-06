package main

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHooksFire(t *testing.T) {
	hooks := Hooks{
		"PostToolUse": {
			{Hook: Hook{Type: "command", Command: "echo first"}},
			{Matcher: "TaskUpdate", Hook: Hook{Type: "command", Command: "echo second"}},
		},
		"Broken": {{Hook: Hook{Type: "command", Command: "exit 1"}}},
	}
	tests := []struct {
		name       string
		event      string
		target     string
		wantAnswer string
		wantErr    bool
	}{
		{name: "unmatched tool runs the open entry only", event: "PostToolUse", target: "Bash", wantAnswer: "first"},
		{name: "matched tool runs both", event: "PostToolUse", target: "TaskUpdate", wantAnswer: "second"},
		{name: "unknown event", event: "Nope", target: ""},
		{name: "failure is reported", event: "Broken", target: "", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			answer, err := hooks.Fire(context.Background(), tc.event, tc.target, []byte("{}"))
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantAnswer, answer)
		})
	}
}

func TestHooksFireRoute(t *testing.T) {
	hooks := Hooks{
		"Stop":       {{Hook: Hook{Type: "command", Command: "cat >/dev/null; echo stopped http://h/turn_stop"}}},
		"PreToolUse": {{Hook: Hook{Type: "command", Command: "cat >/dev/null; echo pre http://h/tool_pre"}}},
	}
	tests := []struct {
		name       string
		route      string
		wantAnswer string
	}{
		{name: "stop route", route: "turn_stop", wantAnswer: "stopped http://h/turn_stop"},
		{name: "tool route", route: "tool_pre", wantAnswer: "pre http://h/tool_pre"},
		{name: "unknown route", route: "nope"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			answer, err := hooks.FireRoute(context.Background(), tc.route, []byte("{}"))
			require.NoError(t, err)
			require.Equal(t, tc.wantAnswer, answer)
		})
	}
}

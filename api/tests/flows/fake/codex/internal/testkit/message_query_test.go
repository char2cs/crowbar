package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/internal/testkit"
)

func sampleMessages() []testkit.Message {
	return []testkit.Message{
		{Method: "item/started", Params: map[string]any{"item": map[string]any{"type": "agentMessage"}}},
		{Method: "item/completed", Params: map[string]any{"item": map[string]any{"type": "agentMessage"}}},
		{Method: "turn/completed", Params: map[string]any{"turn": map[string]any{"status": "completed"}}},
	}
}

func TestTrace(t *testing.T) {
	require.Equal(t, []string{"item/started:agentMessage", "item/completed:agentMessage", "turn/completed"}, testkit.Trace(sampleMessages()))
}

func TestText(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string", value: "x", want: "x"},
		{name: "not a string", value: 3, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, testkit.Text(tc.value))
		})
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		name   string
		method string
		want   string
	}{
		{name: "present", method: "item/completed", want: "item/completed"},
		{name: "absent", method: "nope", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, testkit.Find(sampleMessages(), tc.method).Method)
		})
	}
}

func TestItems(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		itemType string
		want     int
	}{
		{name: "matching", method: "item/started", itemType: "agentMessage", want: 1},
		{name: "wrong type", method: "item/started", itemType: "other", want: 0},
		{name: "wrong method", method: "turn/completed", itemType: "agentMessage", want: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Len(t, testkit.Items(sampleMessages(), tc.method, tc.itemType), tc.want)
		})
	}
}

func TestCompletion(t *testing.T) {
	tests := []struct {
		name     string
		messages []testkit.Message
		want     map[string]any
	}{
		{name: "last completion", messages: sampleMessages(), want: map[string]any{"status": "completed"}},
		{name: "none", messages: sampleMessages()[:1], want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, testkit.Completion(tc.messages))
		})
	}
}

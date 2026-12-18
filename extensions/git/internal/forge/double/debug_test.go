package double_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

func TestDebugRecordsMessagesInOrder(t *testing.T) {
	tests := []struct {
		name     string
		messages []string
	}{
		{name: "none"},
		{name: "one", messages: []string{"a"}},
		{name: "ordered", messages: []string{"a", "b", "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			debug := &double.Debug{}
			for _, message := range tc.messages {
				debug.Debug(message)
			}
			if !slices.Equal(debug.Messages, tc.messages) {
				t.Fatalf("Messages = %v, want %v", debug.Messages, tc.messages)
			}
		})
	}
}

package double_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

type debugRecordsMessagesInOrderCase struct {
	name     string
	messages []string
}

func (tc debugRecordsMessagesInOrderCase) run(t *testing.T) {
	debug := &double.Debug{}
	for _, message := range tc.messages {
		debug.Debug(message)
	}
	if !slices.Equal(debug.Messages, tc.messages) {
		t.Fatalf("Messages = %v, want %v", debug.Messages, tc.messages)
	}
}

func TestDebugRecordsMessagesInOrder(t *testing.T) {
	tests := []debugRecordsMessagesInOrderCase{
		{name: "none"},
		{name: "one", messages: []string{"a"}},
		{name: "ordered", messages: []string{"a", "b", "a"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

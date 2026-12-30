package terminal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

func TestOwner_Key(t *testing.T) {
	tests := []struct {
		name  string
		owner terminal.Owner
		want  string
	}{
		{name: "a thread wins over its space", owner: terminal.Owner{SpaceID: "space", ThreadID: "thread"}, want: "thread"},
		{name: "a space-only owner keys by space", owner: terminal.Owner{SpaceID: "space"}, want: "space"},
		{name: "a row's own wins over its space", owner: terminal.Owner{SpaceID: "space", FolderID: "row"}, want: "row"},
		{name: "a thread wins over its row", owner: terminal.Owner{SpaceID: "space", ThreadID: "thread", FolderID: "row"}, want: "thread"},
		{name: "an empty owner has no key", owner: terminal.Owner{}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, tt.owner.Key()) })
	}
}

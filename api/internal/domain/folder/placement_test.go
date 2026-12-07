package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestPlacement_Parent(t *testing.T) {
	tests := []struct {
		name string
		at   folder.Placement
		want string
	}{
		{"space level", folder.Placement{}, ""},
		{"in a folder", folder.Placement{Folder: "f1"}, "f1"},
		{"under a thread in a folder", folder.Placement{Folder: "f1", ParentThread: "t1"}, "t1"},
		{"under a thread at space level", folder.Placement{ParentThread: "t1"}, "t1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.at.Parent())
		})
	}
}

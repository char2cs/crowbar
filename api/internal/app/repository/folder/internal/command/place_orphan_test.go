package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestRowsWithoutThread(t *testing.T) {
	tree := withThread(t, fixture(t, testSpace), "t-b", folder.Placement{Folder: "u-b"})
	cases := []struct {
		name  string
		known []thread.ID
		want  []thread.ID
	}{
		{"every thread known", []thread.ID{"t-a", "t-b"}, nil},
		{"one thread gone", []thread.ID{"t-b"}, []thread.ID{"t-a"}},
		{"no thread known", nil, []thread.ID{"t-a", "t-b"}},
		{"extra known threads", []thread.ID{"t-a", "t-b", "t-z"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ElementsMatch(t, tc.want, command.RowsWithoutThread(tree, tc.known))
		})
	}
}

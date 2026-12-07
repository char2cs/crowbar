package command_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestRowsWithoutThread(t *testing.T) {
	tree := withThread(t, fixture(t, testSpace), "t-b", folder.Placement{Folder: "u-b"})
	cases := []struct {
		name  string
		known []domain.ThreadID
		want  []domain.ThreadID
	}{
		{"every thread known", []domain.ThreadID{"t-a", "t-b"}, nil},
		{"one thread gone", []domain.ThreadID{"t-b"}, []domain.ThreadID{"t-a"}},
		{"no thread known", nil, []domain.ThreadID{"t-a", "t-b"}},
		{"extra known threads", []domain.ThreadID{"t-a", "t-b", "t-z"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ElementsMatch(t, tc.want, command.RowsWithoutThread(tree, tc.known))
		})
	}
}

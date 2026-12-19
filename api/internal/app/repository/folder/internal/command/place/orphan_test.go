package place_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/place"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestRowsWithoutThread(t *testing.T) {
	tree := spy.WithThread(t, spy.Fixture(t, spy.TestSpace), "t-b", folder.Placement{Folder: "u-b"})
	cases := []struct {
		name  string
		known []domainthread.ID
		want  []domainthread.ID
	}{
		{"every thread known", []domainthread.ID{"t-a", "t-b"}, nil},
		{"one thread gone", []domainthread.ID{"t-b"}, []domainthread.ID{"t-a"}},
		{"no thread known", nil, []domainthread.ID{"t-a", "t-b"}},
		{"extra known threads", []domainthread.ID{"t-a", "t-b", "t-z"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ElementsMatch(t, tc.want, place.RowsWithoutThread(tree, tc.known))
		})
	}
}

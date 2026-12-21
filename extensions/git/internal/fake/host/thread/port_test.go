package threadfake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	threadfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

func TestNewPortCreatesAndListsThreadsOfAFolder(t *testing.T) {
	cases := []struct {
		name     string
		folder   string
		listing  string
		wantSize int
	}{
		{name: "thread listed under its folder", folder: "f1", listing: "f1", wantSize: 1},
		{name: "other folder lists nothing", folder: "f1", listing: "f2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			writer, reader, _, _ := threadfake.NewPort(t.TempDir())
			_, err := writer.Create(state.Spec{SpaceID: "s", Folder: tc.folder})
			expect.NoError(t, err)
			listed, err := reader.List(tc.listing)
			expect.NoError(t, err)
			expect.Equal(t, len(listed), tc.wantSize)
		})
	}
}

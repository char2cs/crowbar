package folderfake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	folderfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/folder"
)

func TestNewPortAllocatesPathsAndStoresIcons(t *testing.T) {
	cases := []struct {
		name  string
		space string
		hint  string
	}{
		{name: "first allocation", space: "s1", hint: "repo"},
		{name: "another space", space: "s2", hint: "other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reader, writer, _, host := folderfake.NewPort(t.TempDir())
			path, err := reader.AllocatePath(tc.space, tc.hint)
			expect.NoError(t, err)
			expect.Equal(t, len(host.Folders.Allocations()), 1)
			expect.Equal(t, path != "", true)
			reference, err := writer.PutIcon([]byte("png"))
			expect.NoError(t, err)
			icon, found := host.Folders.Icon(reference)
			expect.Equal(t, found, true)
			expect.Equal(t, string(icon), "png")
		})
	}
}

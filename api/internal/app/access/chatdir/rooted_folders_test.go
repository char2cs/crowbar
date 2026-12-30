package chatdir_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/chatdir"
	domainplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
)

type placedFolders struct {
	chatdir.Folders
	err error
}

func (p placedFolders) Place(
	context.Context,
	string,
) (
	domainplace.Place,
	error,
) {
	if p.err != nil {
		return domainplace.Place{}, p.err
	}
	return domainplace.Place{Root: "/row"}, nil
}

func TestNewFolders_AChatWithItsOwnDirectoryWorksThere(t *testing.T) {
	own := chats{own: map[string]string{"own": "/checkout"}}
	tests := []struct {
		name   string
		thread string
		chats  chats
		rows   error
		want   string
		fails  bool
	}{
		{name: "a chat whose record names a directory", thread: "own", chats: own, want: "/checkout"},
		{name: "a chat whose record names none opens its row", thread: "mine", chats: own, want: "/row"},
		{name: "a chat whose row cannot be read", thread: "mine", chats: own, rows: errBoom, fails: true},
		{name: "a chat that cannot be read", thread: "mine", chats: chats{err: errBoom}, fails: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			places := chatdir.NewFolders(placedFolders{err: tc.rows}, tc.chats)

			got, err := places.Place(t.Context(), tc.thread)

			require.Equal(t, tc.fails, err != nil)
			assert.Equal(t, tc.want, got.Root)
		})
	}
}

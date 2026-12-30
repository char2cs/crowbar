package structure

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/subtree"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/subtree/port"
)

func NewSubtreeRemover(
	folders interface {
		port.Rows
		port.Edits
	},
	chats port.Chats,
	threads port.Deleter,
	spaces port.Spaces,
) SubtreeRemover {
	return subtree.New(folders, folders, chats, threads, spaces)
}

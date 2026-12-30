package structure

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/subtree"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/subtree/port"
)

func NewSubtreeRemover(
	folders interface {
		port.Marks
		port.Edits
	},
	chats interface {
		port.Chats
		port.Seals
	},
	threads port.Deleter,
	spaces port.Spaces,
) SubtreeRemover {
	return subtree.New(folders, folders, chats, chats, threads, spaces)
}

package family

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Heading struct {
	ID     thread.ID
	Folder string
	Move   ledgermove.Move
}

func (h Heading) wentWith(
	layout tree.Tree,
	leader Heading,
) bool {
	sent := h.Move.With == leader.ID.String() && h.Move.To == leader.Move.To
	_, kept := layout.Folder(h.Move.To)
	lifted := h.Move.To != "" && !kept
	return sent && (lifted || h.Folder == h.Move.To)
}

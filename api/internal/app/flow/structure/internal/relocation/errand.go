package relocation

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type errand struct {
	request.MoveThread

	at   domainfolder.Placement
	with thread.ID
}

func (e errand) thread() thread.ID {
	return thread.ID(e.ID)
}

func (e errand) drop() domainfolder.Drop {
	return domainfolder.Drop{At: e.at, Following: e.Following}
}

func (e errand) move() ledgermove.Move {
	return ledgermove.Move{
		RequestID: e.RequestID,
		To:        e.at.Folder,
		ParentID:  e.at.ParentThread.String(),
		Order:     new(e.at.Order),
		Following: e.Following,
		With:      e.with.String(),
		By:        event.OriginKindUser,
	}
}

func (e errand) seenIn(
	layout tree.Tree,
) errand {
	if len(e.Following) > 0 {
		return e
	}
	below := 0
	for _, item := range layout.Drawn(e.at.Parent()) {
		if item.ID == e.ID {
			continue
		}
		if below >= e.at.Order {
			e.Following = append(e.Following, item.ID)
		}
		below++
	}
	if len(e.Following) == 0 {
		e.at.Order = domainfolder.LastPosition
	}
	return e
}

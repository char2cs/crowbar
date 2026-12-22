package migration

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacyhome"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/handoffrecord"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type LegacySources struct {
	Snapshots  snapshot.Source
	Chats      ownership.Chats
	Ledger     func(home.Home) handoffrecord.Ledger
	Operations operation.Source
}

func NewLegacySources() LegacySources {
	return LegacySources{
		Snapshots:  legacyhome.NewSpace(),
		Chats:      legacyhome.NewFolderChats(),
		Ledger:     legacyhome.NewRows,
		Operations: legacyhome.NewDrop(),
	}
}

package adapter

import (
	gormdb "gorm.io/gorm"

	asynxModels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/adapter/blob"
	buslog "github.com/char2cs/crowbar/api/internal/adapter/log"
	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type Container interface {
	Ledger() *ledgerstore.Store
	Store(
		owner Owner,
	) *gormdb.DB
	Outbox(
		owner Owner,
	) outbox.Outbox
	EventStore(
		owner Owner,
	) (
		asynxModels.Store,
		bool,
	)
	SnapshotStore(
		owner Owner,
	) (
		asynxModels.SnapshotStore,
		bool,
	)
	Log() buslog.Log
	Blobs() blob.Store
	Home() home.Home
	Close() error
}

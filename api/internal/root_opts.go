package internal

import (
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/logring"
)

type rootOpts struct {
	homeDir    string
	logs       logring.Ring
	migrateLog *slog.Logger
	clock      Clock
	commitHook func(fact string)
	bindLeases func(count ExpiredLeases)
}

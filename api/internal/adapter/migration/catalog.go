package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/owneronly"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/retirelegacy"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migratecatalog "github.com/char2cs/crowbar/api/internal/core/migrate/catalog"
)

func Catalog() (
	*migratecatalog.Catalog,
	error,
) {
	cat, err := migrate.NewCatalog(catalog.Steps(chatledger.Plan, retirelegacy.Plan(retireLedger()), owneronly.Plan, splitviewdb.Plan)...)
	if err != nil {
		return nil, fmt.Errorf("migration: catalog: %w", err)
	}
	return cat, nil
}

func retireLedger() retirelegacy.Ledger {
	return retirelegacy.Ledger{
		Step:    migratestep.ID{Number: catalog.ChatLedger, Name: catalog.ChatLedgerName},
		Layout:  catalog.LegacyLayout,
		Settled: chatledger.Settled,
	}
}

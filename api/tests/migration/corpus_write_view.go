package migration

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

const corpusBatch = 200

func writeCorpusView(
	ctx context.Context,
	path string,
	world corpusWorld,
) error {
	return withCorpusDB(ctx, path, func(db *gorm.DB) error {
		models := []any{
			&legacyProject{}, &legacyRepository{}, &legacyClient{}, &legacyTerminalProfile{},
			&legacyTerminalSession{}, &legacyAgentProviderPreference{}, &legacyAgentPermissionDefault{},
			&legacyAgentModelManifestFetch{}, &legacyAgentChatTelemetry{}, &legacyOperation{},
		}
		if err := db.AutoMigrate(models...); err != nil {
			return fmt.Errorf("corpus: migrate view: %w", err)
		}
		return errors.Join(
			createRows(db, world.projects),
			createRows(db, world.repos),
			createRows(db, world.clients),
			createRows(db, world.profiles),
			createRows(db, world.sessions),
			createRows(db, world.preferences),
			createRows(db, world.telemetry),
			createRows(db, world.operations),
			createRows(db, []legacyAgentPermissionDefault{{ID: legacyDefaultKey, Level: corpusPermission}}),
			createRows(db, []legacyAgentModelManifestFetch{{ID: legacyDefaultKey, Enabled: true}}),
		)
	})
}

func createRows[T any](
	db *gorm.DB,
	rows []T,
) error {
	if len(rows) == 0 {
		return nil
	}
	if err := db.CreateInBatches(rows, corpusBatch).Error; err != nil {
		return fmt.Errorf("corpus: insert %T: %w", rows, err)
	}
	return nil
}

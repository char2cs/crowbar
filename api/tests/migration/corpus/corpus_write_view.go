package corpus

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/database"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/agent"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/operation"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/terminal"

	"gorm.io/gorm"
)

const corpusBatch = 200

func writeCorpusView(
	ctx context.Context,
	path string,
	world draft.World,
) error {
	return database.Write(ctx, path, func(db *gorm.DB) error {
		models := []any{
			&legacy.Project{}, &legacy.Repository{}, &legacy.Client{}, &terminal.Profile{},
			&terminal.Session{}, &agent.ProviderPreference{}, &agent.PermissionDefault{},
			&agent.ModelManifestFetch{}, &agent.ChatTelemetry{}, &operation.Operation{},
		}
		if err := db.AutoMigrate(models...); err != nil {
			return fmt.Errorf("corpus: migrate view: %w", err)
		}
		return errors.Join(
			createRows(db, world.Projects),
			createRows(db, world.Repos),
			createRows(db, world.Clients),
			createRows(db, world.Profiles),
			createRows(db, world.Sessions),
			createRows(db, world.Preferences),
			createRows(db, world.Telemetry),
			createRows(db, world.Operations),
			createRows(db, []agent.PermissionDefault{{ID: agent.DefaultKey, Level: draft.Permission}}),
			createRows(db, []agent.ModelManifestFetch{{ID: agent.DefaultKey, Enabled: true}}),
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

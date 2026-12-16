//go:build tinygo

package importset

import (
	witmigration "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/migration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/migration"
)

func migrationImports() migration.Imports {
	return migration.Imports{
		Handoff: witmigration.Handoff,
	}
}

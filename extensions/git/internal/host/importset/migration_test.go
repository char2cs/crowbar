//go:build tinygo

package importset

import "testing"

func TestMigrationImportsAreBound(t *testing.T) {
	assertBound(t, migrationImports())
}

//go:build tinygo

package imports

import "testing"

func TestMigrationImportsAreBound(t *testing.T) {
	assertBound(t, migrationImports())
}

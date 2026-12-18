package sourcefix_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/handoffscanfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/sourcefix"
)

func TestWriteLedgerRows_CreatesTheStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "ledger.db")

	sourcefix.WriteLedgerRows(t, path, handoffscanfix.MoveRow(t, "", "", "f1"))

	assert.FileExists(t, path)
}

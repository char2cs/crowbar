package splitfix_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/splitfix"
)

func TestWithDB_OpensRunsAndClosesTheDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "view.db")
	ran := false

	splitfix.WithDB(t, path, func(db *gorm.DB) {
		ran = true
		assert.NoError(t, db.Exec("CREATE TABLE t (id TEXT)").Error)
	})

	assert.True(t, ran)
	assert.FileExists(t, path)
}

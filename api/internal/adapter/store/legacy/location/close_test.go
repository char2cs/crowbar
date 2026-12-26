package location_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gormdb "gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func closeGorm(
	db *gormdb.DB,
) error {
	return location.CloseGorm(db, "agents.db")
}

func TestClosers(t *testing.T) {
	tests := []struct {
		name  string
		close func(*gormdb.DB) error
		want  string
	}{
		{name: "the view database", close: location.Close, want: "view.db handle"},
		{name: "an existing database", close: location.CloseExisting, want: "database handle"},
		{name: "a named database", close: closeGorm, want: "agents.db handle"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "a.db"))
			require.NoError(t, err)

			require.NoError(t, tt.close(db))
			assert.ErrorContains(t, tt.close(&gormdb.DB{Config: &gormdb.Config{}}), tt.want)
		})
	}
	require.NoError(t, location.CloseExisting(nil))
}

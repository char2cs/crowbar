package placementsfix_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/placementsfix"
)

type doc struct {
	Name string `json:"name"`
}

func TestWriteLog_WritesEachHistory(t *testing.T) {
	path := placementsfix.WriteLog(t, map[string][]doc{"a": {{Name: "one"}, {Name: "two"}}})

	assert.FileExists(t, path)
}

func TestWriteLogAt_CreatesMissingDirectories(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deep", "events.db")

	placementsfix.WriteLogAt(t, path, map[string][]doc{"a": {{Name: "one"}}})

	assert.FileExists(t, path)
}

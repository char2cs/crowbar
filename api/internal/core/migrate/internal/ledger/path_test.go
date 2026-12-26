package ledger

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPath(t *testing.T) {
	h := testutil.FixtureHome(t)

	assert.Equal(t, filepath.Join(h.MigrateDir(), "ledger.jsonl"), Path(h))
}

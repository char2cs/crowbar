package viewhome_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"
)

func TestExecViewDB_CreatesTheViewDatabase(t *testing.T) {
	h := testutil.FixtureHome(t)

	viewhome.ExecViewDB(t, h, "CREATE TABLE t (id TEXT)")

	assert.FileExists(t, h.State()+"/view.db")
}

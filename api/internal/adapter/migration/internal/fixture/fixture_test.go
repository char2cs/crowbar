package fixture_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestExecViewDB_CreatesTheViewDatabase(t *testing.T) {
	h := testutil.FixtureHome(t)

	fixture.ExecViewDB(t, h, "CREATE TABLE t (id TEXT)")

	assert.FileExists(t, h.State()+"/view.db")
}

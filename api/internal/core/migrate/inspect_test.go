package migrate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func allImplemented(
	int,
) bool {
	return true
}

func TestInspect_ReportsAHomeThatWasNeverOpened(t *testing.T) {
	h := testutil.FixtureHome(t)
	cat, err := migrate.NewCatalog()
	require.NoError(t, err)

	report, err := migrate.Inspect(context.Background(), h, cat, allImplemented, setting.Options{})

	require.NoError(t, err)
	assert.Equal(t, h.Root(), report.Home)
}

func TestInspect_RefusesALayoutNewerThanTheCatalogKnows(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	cat, err := migrate.NewCatalog()
	require.NoError(t, err)

	_, err = migrate.Inspect(context.Background(), h, cat, allImplemented, setting.Options{})

	var halted *halt.Halt
	require.ErrorAs(t, err, &halted)
	assert.Equal(t, halt.LayoutNewer, halted.Reason)
}

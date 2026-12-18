package fixture_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestBootLegacy_RunsPreOpenAndFinishes(t *testing.T) {
	sess := fixture.BootLegacy(t, testutil.FixtureHome(t))

	fixture.FinishLegacy(t, sess)
	require.NotNil(t, sess)
}

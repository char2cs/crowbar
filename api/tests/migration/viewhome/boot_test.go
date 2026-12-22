package viewhome_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"
)

func TestBootLegacy_LeavesAnOpenSession(t *testing.T) {
	sess := viewhome.BootLegacy(t, testutil.FixtureHome(t))

	assert.NotNil(t, sess)
}

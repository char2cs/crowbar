package ledgercorpus_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/ledgercorpus"
)

func TestWriteLegacy_WritesTheDatabasesTheConverterReads(t *testing.T) {
	h := testutil.FixtureHome(t)

	ledgercorpus.WriteLegacy(t, h, ledgercorpus.ChatB())

	require.FileExists(t, filepath.Join(h.Store(), chatdb.RunnerDB))
	assert.NotEmpty(t, ledgercorpus.Files(t, h.Store()))
	assert.Positive(t, ledgercorpus.Records(ledgercorpus.ChatB()))
}

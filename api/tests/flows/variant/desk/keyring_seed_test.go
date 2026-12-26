package desk_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

func TestAKeyringSeedIsKeptForTheShellThatIsLaunched(t *testing.T) {
	home := sandbox.Home{Logs: t.TempDir()}
	none, err := desk.KeyringSeed(home)
	require.NoError(t, err)
	require.Empty(t, none)
	require.NoError(t, desk.SeedKeyring(home, "value"))
	kept, err := desk.KeyringSeed(home)
	require.NoError(t, err)
	require.Equal(t, "value", kept)
}

func TestAKeyringSeedThatCannotBeReadOrWrittenIsReported(t *testing.T) {
	home := sandbox.Home{Logs: t.TempDir()}
	require.NoError(t, os.Mkdir(filepath.Join(home.Logs, "keyring-seed.json"), 0o700))
	_, err := desk.KeyringSeed(home)
	require.Error(t, err)
	require.Error(t, desk.SeedKeyring(home, "value"))
}

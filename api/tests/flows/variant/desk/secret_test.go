package desk_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

func TestSecretsAreKeptForTheShellThatIsLaunched(t *testing.T) {
	home := sandbox.Home{Logs: t.TempDir()}
	none, err := desk.Secrets(home)
	require.NoError(t, err)
	require.Empty(t, none)
	first := desk.Secret{Service: "s", Account: "a", Value: "one"}
	second := desk.Secret{Service: "s", Account: "b", Value: "two"}
	require.NoError(t, desk.AddSecret(home, first))
	require.NoError(t, desk.AddSecret(home, second))
	kept, err := desk.Secrets(home)
	require.NoError(t, err)
	require.Equal(t, []desk.Secret{first, second}, kept)
}

func TestSecretsThatCannotBeReadAreReported(t *testing.T) {
	home := sandbox.Home{Logs: t.TempDir()}
	require.NoError(t, os.WriteFile(filepath.Join(home.Logs, "keyring-seed.json"), []byte("nonsense"), 0o600))
	_, err := desk.Secrets(home)
	require.Error(t, err)
	require.Error(t, desk.AddSecret(home, desk.Secret{}))
}

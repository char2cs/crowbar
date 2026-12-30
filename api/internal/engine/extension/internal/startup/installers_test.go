package startup_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/startup"
)

func TestInstallersMakeOneForEachListedExtension(t *testing.T) {
	installers := startup.Installers(t.TempDir(), nil, nil)

	require.NotNil(t, installers("git"))
}

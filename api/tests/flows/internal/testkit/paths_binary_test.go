package testkit_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
)

func TestPathsBinaryReportsTheCrowbarDirUnderHome(t *testing.T) {
	home := t.TempDir()
	cmd := exec.CommandContext(t.Context(), testkit.PathsBinary(t), "paths")
	cmd.Env = []string{"HOME=" + home}
	out, err := cmd.Output()
	require.NoError(t, err)
	require.JSONEq(t, `{"home":"`+filepath.Join(home, testkit.StubCrowbarDir)+`"}`, string(out))
}

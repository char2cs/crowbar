package binpath

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGit_RunsTheSameGitAsPath(t *testing.T) {
	want, err := exec.CommandContext(t.Context(), "git", "--version").Output()
	if err != nil {
		t.Skip("no git on PATH")
	}
	got, err := exec.CommandContext(t.Context(), Git(), "--version").Output()
	require.NoError(t, err, "the resolved git must run")

	assert.Equal(t, strings.TrimSpace(string(want)), strings.TrimSpace(string(got)))
}

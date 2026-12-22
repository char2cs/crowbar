package fileview_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRefused(
	t *testing.T,
) {
	err := error(fileview.Refused{Extension: "git", Reason: "locked"})

	require.ErrorIs(t, err, fileview.ErrRefused)
	assert.Equal(t, problem.Forbidden, problem.CodeOf(err))
	assert.Contains(t, err.Error(), "git: locked")
}

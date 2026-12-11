package document_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	access "github.com/char2cs/crowbar/api/internal/app/access/document"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRefused(
	t *testing.T,
) {
	err := error(access.Refused{Extension: "git", Reason: "locked"})

	require.ErrorIs(t, err, access.ErrRefused)
	assert.Equal(t, problem.Forbidden, problem.CodeOf(err))
	assert.Contains(t, err.Error(), "git: locked")
}

package spy

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Applied(
	t *testing.T,
	cmd Step,
	current *ledger.Aggregate,
) ledger.Aggregate {
	t.Helper()
	require.NoError(t, cmd.Validate(current))
	return cmd.EmitEvent(current)
}

const (
	TestHome  = "/h"
	ExtDir    = "/h/spaces/space-1/git/"
	Extension = "git"
)

const ImportedPath = "/home/u/.crowbar/projects/p/slug/feat/worktree"

func RefusedWith(
	t *testing.T,
	cmd Step,
	current *ledger.Aggregate,
	want problem.Code,
) {
	t.Helper()
	err := cmd.Validate(current)
	require.Error(t, err)
	assert.Equal(t, want, problem.CodeOf(err))
	if current == nil {
		assert.Empty(t, cmd.EmitEvent(nil).Allocations)
		return
	}
	assert.Equal(t, *current, cmd.EmitEvent(current))
}

type Step interface {
	Validate(current *ledger.Aggregate) error
	EmitEvent(current *ledger.Aggregate) ledger.Aggregate
}

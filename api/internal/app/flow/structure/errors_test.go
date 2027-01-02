package structure_test

import (
	"fmt"
	"testing"

	asynxmodels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/refusal"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/removal"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestEveryRefusalOfAMoveOrADeletionIsSaidInPlainWords(t *testing.T) {
	refusals := []error{
		row.Cycle("move"),
		row.NotContainer("move"),
		row.CrossOwner("move"),
		row.SubtreeWorking("move"),
		row.Missing("delete"),
		row.OwnerOnly("delete"),
		row.Invalid("move", "a folder stays in its own Space"),
		removal.ErrOwnedFolder,
		removal.ErrSubtreeWorking,
		refusal.ErrMoveElsewhere,
		refusal.ErrCheckoutMissing,
		refusal.ErrRequestIDRequired,
		refusal.MoveRefused{Extension: "git", Reason: "this branch is locked"},
		refusal.RuleOwnerOff{Extension: "git"},
		agent.ErrMoveTargetBusy,
	}
	insides := []string{"asynx", "pipeline", "validation", "folder:", "thread:", "structure:", "such row", "its owner"}

	for _, refused := range refusals {
		t.Run(refused.Error(), func(t *testing.T) {
			requirePlain(t, refused, insides)
		})
	}
}

func requirePlain(
	t *testing.T,
	refused error,
	insides []string,
) {
	t.Helper()
	alone := problem.Of(refused).Message
	for _, marker := range []error{asynxmodels.ErrPipelineFailed, asynxmodels.ErrValidation} {
		sent := fmt.Errorf("structure: move: %w", fmt.Errorf("%w: %w", marker, refused))
		require.Equal(t, alone, problem.Of(sent).Message)
	}
	for _, word := range insides {
		assert.NotContains(t, alone, word)
	}
}

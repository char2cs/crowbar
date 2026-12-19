package stepverb_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/spawnplan"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/stepverb"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyStep_RefusesAnUnknownVerb(t *testing.T) {
	ctx := scratch(t)

	_, err := spawnplan.Plan(probe(t, "config_injection:\n  - telepathy: {}\n"), ctx, nil, nil, nil)

	require.ErrorIs(t, err, stepverb.ErrUnknownVerb)
	assert.NoDirExists(t, ctx.Tmp, "a refused plan must not leave its spawn dir behind")
}

func scratch(
	t *testing.T,
) model.TemplateCtx {
	t.Helper()
	return model.TemplateCtx{Tmp: t.TempDir(), Cwd: t.TempDir()}
}

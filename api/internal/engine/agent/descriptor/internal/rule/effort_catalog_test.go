package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestEffortCatalog_AcceptsEmptyAvailableWhenModelDiscoverDeclared(t *testing.T) {
	d := withModelDiscover(valid())
	d.Effort = &spec.EffortSpec{
		Strategy: spec.DeliveryRestartTUI,
		Apply:    []spec.InjectStep{passArg(map[string]any{"arg": "--effort", "value": "{effort}"})},
	}

	require.NoError(t, rule.Apply(d), "efforts come from the same probe as model.discover — no static map needed")
}

func TestEffortCatalog_AcceptsEmptyAvailableWhenModelManifestDeclared(t *testing.T) {
	d := withModelManifest(valid())
	d.Effort = &spec.EffortSpec{
		Strategy: spec.DeliveryRestartTUI,
		Apply:    []spec.InjectStep{passArg(map[string]any{"arg": "--effort", "value": "{effort}"})},
	}

	require.NoError(t, rule.Apply(d), "efforts come from the same manifest rows as the model list — no static map needed")
}

func TestSelection_ReportsTheSameBadKeyEveryRun(t *testing.T) {
	for range 20 {
		d := withSelection(valid())
		d.Effort.Available = map[string][]string{"a": {}, "z": {}}
		err := rule.Apply(d)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `effort.available["a"] is empty`)
	}
}

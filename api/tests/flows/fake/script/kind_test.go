package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestKindsAreAccepted(t *testing.T) {
	kinds := []script.Kind{
		script.KindText, script.KindEcho, script.KindReason, script.KindSleep, script.KindHang,
		script.KindGarbage, script.KindPost, script.KindTool, script.KindAsk, script.KindElicit,
		script.KindSubagent, script.KindPlan, script.KindPlanStep, script.KindTelemetry, script.KindDiff,
		script.KindCompact, script.KindRepeat, script.KindSlowExit, script.KindLoseSession, script.KindStop,
		script.KindFail, script.KindScreen, script.KindExit, script.KindMCP, script.KindReceipt, script.KindRefuse,
		script.KindDraft, script.KindJoin, script.KindIgnore, script.KindQuitStop, script.KindRetry, script.KindRelease,
	}
	for _, kind := range kinds {
		t.Run(string(kind), func(t *testing.T) {
			var step script.Step
			require.NoError(t, yaml.Unmarshal([]byte("{do: "+string(kind)+"}"), &step))
			require.Equal(t, kind, step.Kind)
		})
	}
}

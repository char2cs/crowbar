package stepkind_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestKindsAreAccepted(t *testing.T) {
	kinds := []stepkind.Kind{
		stepkind.KindText, stepkind.KindEcho, stepkind.KindReason, stepkind.KindSleep, stepkind.KindHang,
		stepkind.KindGarbage, stepkind.KindPost, stepkind.KindTool, stepkind.KindAsk, stepkind.KindElicit,
		stepkind.KindSubagent, stepkind.KindPlan, stepkind.KindPlanStep, stepkind.KindTelemetry, stepkind.KindDiff,
		stepkind.KindCompact, stepkind.KindRepeat, stepkind.KindSlowExit, stepkind.KindLoseSession, stepkind.KindStop,
		stepkind.KindFail, stepkind.KindScreen, stepkind.KindExit, stepkind.KindMCP, stepkind.KindReceipt, stepkind.KindRefuse,
		stepkind.KindDraft, stepkind.KindJoin, stepkind.KindIgnore, stepkind.KindQuitStop, stepkind.KindRetry, stepkind.KindRelease,
	}
	for _, kind := range kinds {
		t.Run(string(kind), func(t *testing.T) {
			var step sequence.Step
			require.NoError(t, yaml.Unmarshal([]byte("{do: "+string(kind)+"}"), &step))
			require.Equal(t, kind, step.Kind)
		})
	}
}

package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/sequence"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestKindsAreAccepted(t *testing.T) {
	kinds := []contract.Kind{
		contract.KindText, contract.KindEcho, contract.KindReason, contract.KindSleep, contract.KindHang, contract.KindHold,
		contract.KindGarbage, contract.KindPost, contract.KindTool, contract.KindAsk, contract.KindElicit,
		contract.KindSubagent, contract.KindPlan, contract.KindPlanStep, contract.KindTelemetry, contract.KindDiff,
		contract.KindCompact, contract.KindRepeat, contract.KindSlowExit, contract.KindLoseSession, contract.KindStop,
		contract.KindFail, contract.KindScreen, contract.KindExit, contract.KindMCP, contract.KindReceipt, contract.KindRefuse,
		contract.KindDraft, contract.KindJoin, contract.KindIgnore, contract.KindQuitStop, contract.KindRetry, contract.KindRelease,
	}
	for _, kind := range kinds {
		t.Run(string(kind), func(t *testing.T) {
			var step sequence.Step
			require.NoError(t, yaml.Unmarshal([]byte("{do: "+string(kind)+"}"), &step))
			require.Equal(t, kind, step.Kind)
		})
	}
}

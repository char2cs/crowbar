package launch_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/launch"
)

type fixedArgs struct {
	resume   string
	declared bool
}

func (a fixedArgs) ResumeArg(
	*descriptor.Descriptor,
) (
	string,
	bool,
) {
	return a.resume, a.declared
}

func (a fixedArgs) SessionAssignArg(
	*descriptor.Descriptor,
) (
	string,
	bool,
) {
	return a.resume, a.declared
}

func TestSessionLaunchStepsSplitTheDeclaredArgIntoOnePositionalStepEach(t *testing.T) {
	tests := []struct {
		name string
		args fixedArgs
		want []modelspawn.Step
	}{
		{"extra spaces are ignored", fixedArgs{resume: "  --a   --b ", declared: true}, []modelspawn.Step{
			{Verb: "pass_arg", Args: map[string]any{"positional": "--a"}},
			{Verb: "pass_arg", Args: map[string]any{"positional": "--b"}},
		}},
		{"an undeclared arg passes nothing", fixedArgs{resume: "--a"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := launch.SessionLaunch{ResumeID: "s-1"}.Steps(tc.args, descriptorOf(t, "claude"))

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSessionLaunchStepsRefuseAnAssignRowThatIsNotASessionBinding(t *testing.T) {
	broken := ledger.Row{Kind: ledger.KindSessionBound, Body: []byte("not json")}

	_, err := launch.SessionLaunch{Assign: &broken}.Steps(fixedArgs{}, descriptorOf(t, "claude"))

	assert.Error(t, err)
}

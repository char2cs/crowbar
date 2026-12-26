package serving_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   serving.Behaviour
		err    error
	}{
		{name: "only the script name", script: serving.ScriptName},
		{name: "flags switch fields on", script: serving.ScriptName + serving.ScriptSplit + serving.Torn + serving.ScriptSplit + serving.Live, want: serving.Behaviour{Torn: true, Live: true}},
		{name: "unknown flag", script: serving.ScriptName + serving.ScriptSplit + "nonsense", err: serving.ErrUnknown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := serving.ParseBehaviour(tc.script)

			require.ErrorIs(t, err, tc.err)
			require.Equal(t, tc.want, got)
		})
	}
}

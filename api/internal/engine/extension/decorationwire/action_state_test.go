package decorationwire_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestActionStates(t *testing.T) {
	tests := []struct {
		name  string
		given []wittypes.ActionState
		want  string
	}{
		{name: "none is a list", given: []wittypes.ActionState{}, want: `[]`},
		{name: "params are never null", given: []wittypes.ActionState{{Id: "a", Params: []witabi.Tuple2[string, string]{}}}, want: `[{"id":"a","enabled":false,"params":[]}]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wired := decorationwire.FromActionStates(tt.given)

			data, err := json.Marshal(wired)

			require.NoError(t, err)
			require.Equal(t, tt.want, string(data))
			require.Equal(t, tt.given, decorationwire.WitActionStates(wired))
		})
	}
}

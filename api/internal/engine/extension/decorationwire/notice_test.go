package decorationwire_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type noticeCase struct {
	name  string
	given wittypes.Notice
	want  string
	fails bool
}

func (c noticeCase) check(
	t *testing.T,
) {
	wired, err := decorationwire.FromNotice(c.given)
	require.Equal(t, c.fails, err != nil)
	if c.fails {
		return
	}
	data, err := json.Marshal(wired)
	require.NoError(t, err)
	restored, err := wired.Wit()

	require.NoError(t, err)
	require.Equal(t, c.want, string(data))
	require.Equal(t, c.given, restored)
}

func TestNotice(t *testing.T) {
	tests := []noticeCase{
		{name: "params are never null", given: wittypes.Notice{Text: "x", Params: []witabi.Tuple2[string, string]{}}, want: `{"text":"x","tone":"neutral","params":[]}`},
		{name: "a tone without a name", given: wittypes.Notice{Tone: 99}, fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

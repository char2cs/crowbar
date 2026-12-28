package logstatus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestLogStatusLineIsNamedAsTheWITNamesIt(t *testing.T) {
	tests := []struct {
		tone wittypes.Tone
		want string
	}{
		{wittypes.ToneNeutral, "neutral"},
		{wittypes.ToneMuted, "muted"},
		{wittypes.TonePositive, "positive"},
		{wittypes.ToneNegative, "negative"},
		{wittypes.ToneWarning, "warning"},
		{wittypes.ToneAccent, "accent"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			named := logstatus.Line{Tone: tt.tone, Text: "x"}.Named()

			require.Equal(t, notice.StatusLine{Tone: tt.want, Text: "x"}, named)
		})
	}
}

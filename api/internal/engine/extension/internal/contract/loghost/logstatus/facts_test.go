package logstatus_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func TestLogFactsAreNamedAsTheWITNamesThem(t *testing.T) {
	held := logstatus.Facts{Title: "Programs", Rows: []logstatus.Fact{{Label: "Git", Value: "2", Tone: wittypes.ToneNegative, Note: "n"}}}

	require.Equal(t, notice.Facts{Title: "Programs", Rows: []notice.Fact{{Label: "Git", Value: "2", Tone: "negative", Note: "n"}}}, held.Named())
	require.Zero(t, logstatus.Facts{}.Named())
}

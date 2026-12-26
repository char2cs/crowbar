//go:build roundtrip

package work_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtlog "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/log"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

func TestLogReachesHost(t *testing.T) {
	host := harness.Require(t, "log")
	assert.Equal(t,
		[]rtlog.Level{rtlog.LevelDebug, rtlog.LevelInfo, rtlog.LevelWarn, rtlog.LevelError},
		host.Log.Levels(),
	)
	statuses := host.Log.Statuses()
	require.Len(t, statuses, 1)
	tones := make([]rttypes.Tone, 0, len(statuses[0]))
	for _, line := range statuses[0] {
		tones = append(tones, line.F0)
	}
	assert.Equal(t, fixture.AllTones(), tones)
}

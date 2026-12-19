//go:build roundtrip

package work_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"

	"github.com/stretchr/testify/assert"
)

func TestChildKillAndDrop(t *testing.T) {
	host := harness.Require(t, "process")
	assert.Equal(t, 1, host.Process.Kills())
	assert.Equal(t, 1, host.Process.Drops())
}

//go:build roundtrip

package roundtrip

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestChildKillAndDrop(t *testing.T) {
	host := requireScenario(t, "process")
	assert.Equal(t, 1, host.Process.Kills())
	assert.Equal(t, 1, host.Process.Drops())
}

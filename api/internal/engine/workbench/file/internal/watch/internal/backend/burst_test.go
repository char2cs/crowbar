package backend

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func TestBurst_MergesOpsPerPathInFirstSeenOrder(t *testing.T) {
	b := NewBurst()
	t.Cleanup(b.Stop)

	b.Add("a", stream.OpCreate)
	b.Add("b", stream.OpWrite)
	b.Add("a", stream.OpWrite)

	assert.Equal(t, []stream.Event{{Name: "a", Op: stream.OpCreate | stream.OpWrite}, {Name: "b", Op: stream.OpWrite}}, b.Take())
	assert.Empty(t, b.Take(), "take empties the burst")
}

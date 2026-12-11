package file

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWatches(
	t *testing.T,
) {
	open := newWatches()
	open.add(watch{key: "a", space: "s1"})
	open.add(watch{key: "b", space: "s2"})
	open.add(watch{key: "a", root: "/moved", space: "s1"})
	open.add(watch{key: "c", space: "s1"})
	open.remove("c")
	open.remove("missing")

	assert.Equal(t, []watch{{key: "a", root: "/moved", space: "s1"}}, open.inSpace("s1"))
	assert.Equal(t, []watch{{key: "b", space: "s2"}}, open.inSpace("s2"))
	assert.Empty(t, open.inSpace("s3"))
}

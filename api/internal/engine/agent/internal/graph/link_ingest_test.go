package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLinkIngest_TheWatchingEdgeIsBound(t *testing.T) {
	built := build(t)

	_, err0 := built.Watching.Get()

	assert.NoError(t, err0)
}

package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLinkDelivery_TheSendAndSnapshotEdgesAreBound(t *testing.T) {
	built := build(t)

	_, err0 := built.Send.Get()
	_, err1 := built.Changes.Get()

	assert.NoError(t, err0)
	assert.NoError(t, err1)
}

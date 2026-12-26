package graph_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLinkRunner_TheStopAndResumeEdgesAreBound(t *testing.T) {
	built := build(t)

	_, err0 := built.Stopper.Get()
	_, err1 := built.Resuming.Get()

	assert.NoError(t, err0)
	assert.NoError(t, err1)
}

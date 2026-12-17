package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenHub_BuildsTheStreamHub(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.hub)
}

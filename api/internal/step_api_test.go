package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenAPI_BuildsTheHandler(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.api)
}

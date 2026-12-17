package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenApp_AndReconcile_BuildAndBootTheApplication(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.app)
}

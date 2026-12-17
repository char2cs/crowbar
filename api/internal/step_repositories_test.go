package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenRepositories_BuildsTheRepositories(
	t *testing.T,
	built layers,
) {

	assert.NotNil(t, built.repos)
}

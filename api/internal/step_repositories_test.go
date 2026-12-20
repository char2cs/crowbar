package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func checkOpenRepositories_BuildsTheRepositories(
	t *testing.T,
	built builtStack,
) {
	assert.NotNil(t, built.Repos)
}

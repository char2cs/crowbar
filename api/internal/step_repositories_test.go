package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenRepositories_BuildsTheRepositories(t *testing.T) {
	built := fullLayers(t)

	assert.NotNil(t, built.repos)
}

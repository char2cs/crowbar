package app_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRepositories_OpensEveryRepository(t *testing.T) {
	repos := newRepositories(t)

	assertWired(t, reflectOf(repos), "Repositories")
	spaces, err := repos.Space.Reader.List(t.Context())
	require.NoError(t, err)
	assert.Empty(t, spaces)
}

func TestRepositories_CloseIsRepeatable(t *testing.T) {
	repos := newRepositories(t)

	assert.NotPanics(t, func() {
		repos.Close()
		repos.Close()
	})
}

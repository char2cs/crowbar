package secret_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
)

func TestNew(t *testing.T) {
	keychain, purger := secret.New(newFakeBackend(), quiet())
	require.NotNil(t, keychain)
	require.NotNil(t, purger)
}

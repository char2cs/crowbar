package conform_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func TestGate_AnUnknownProviderIsNotBlocked(t *testing.T) {
	gate := conform.NewGate(memoryCatalog{})

	require.NoError(t, gate.Require("home", "ghost"))
}

func TestGate_ARefusedOverrideRunsTheShippedDescriptor(t *testing.T) {
	gate := conform.NewGate(memoryCatalog{
		embedded:  map[string][]byte{"claude": cleanDescriptor("claude")},
		overrides: map[string][]byte{"claude": []byte(blockedDescriptor)},
	})

	require.NoError(t, gate.Require("home", "claude"))
}

func TestGate_AnOverrideWithNoShippedDefaultIsBlocked(t *testing.T) {
	gate := conform.NewGate(memoryCatalog{overrides: map[string][]byte{"acme": []byte(blockedDescriptor)}})

	require.ErrorIs(t, gate.Require("home", "acme"), conform.ErrBlocked)
}

func TestGate_AShippedDescriptorWithErrorsIsBlocked(t *testing.T) {
	gate := conform.NewGate(memoryCatalog{embedded: map[string][]byte{"acme": []byte(blockedDescriptor)}})

	require.ErrorIs(t, gate.Require("home", "acme"), conform.ErrBlocked)
}

func TestGate_ACachedReportIsRevalidatedWhenTheSourceChanges(t *testing.T) {
	embedded := map[string][]byte{"acme": cleanDescriptor("acme")}
	gate := conform.NewGate(memoryCatalog{embedded: embedded})
	require.NoError(t, gate.Require("home", "acme"))
	require.NoError(t, gate.Require("home", "acme"))

	embedded["acme"] = []byte(blockedDescriptor)

	require.ErrorIs(t, gate.Require("home", "acme"), conform.ErrBlocked)
}

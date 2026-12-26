package selection_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/selection"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
)

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	choices []domainagent.Provider
	level   string
	saved   []domainagent.ProviderPreference
	err     error
}

func (f *fakeEngine) Choices(
	_ context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	return f.choices, f.err
}

func (f *fakeEngine) SetChoices(
	_ context.Context,
	prefs []domainagent.ProviderPreference,
) error {
	f.saved = prefs
	return f.err
}

func (f *fakeEngine) DefaultPermissionLevel(
	_ context.Context,
) (
	level string,
	err error,
) {
	return f.level, f.err
}

func (f *fakeEngine) SetDefaultPermissionLevel(
	_ context.Context,
	level string,
) error {
	f.level = level
	return f.err
}

func TestReplaceChoicesReturnsTheResolvedChoices(t *testing.T) {
	t.Parallel()

	prefs := []domainagent.ProviderPreference{{ProviderID: "claude", Disabled: true}}
	engine := &fakeEngine{choices: []domainagent.Provider{{ID: "claude"}}}

	got, err := selection.New(engine, engine).ReplaceChoices(t.Context(), prefs)

	require.NoError(t, err)
	assert.Equal(t, prefs, engine.saved)
	assert.Equal(t, engine.choices, got)
}

func TestDefaultPermissionLevelMapsToTheEngine(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{level: "trusted"}
	service := selection.New(engine, engine)

	level, err := service.DefaultPermissionLevel(t.Context())
	require.NoError(t, err)
	require.NoError(t, service.SetDefaultPermissionLevel(t.Context(), "guarded"))

	assert.Equal(t, "trusted", level)
	assert.Equal(t, "guarded", engine.level)
}

func TestEngineErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(selection.Selection) error
	}{
		{name: "replace choices", call: func(s selection.Selection) error { _, err := s.ReplaceChoices(t.Context(), nil); return err }},
		{name: "default level", call: func(s selection.Selection) error { _, err := s.DefaultPermissionLevel(t.Context()); return err }},
		{name: "set default level", call: func(s selection.Selection) error { return s.SetDefaultPermissionLevel(t.Context(), "x") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			engine := &fakeEngine{err: errEngine}

			require.ErrorIs(t, tc.call(selection.New(engine, engine)), errEngine)
		})
	}
}

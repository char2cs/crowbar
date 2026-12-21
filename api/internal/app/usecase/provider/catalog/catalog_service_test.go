package catalog_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/catalog"
	domainagent "github.com/char2cs/crowbar/api/internal/domain/agent"
)

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	providers []domainagent.Provider
	choices   []domainagent.Provider
	models    map[string][]string
	err       error
}

func (f *fakeEngine) List(
	_ context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	return f.providers, f.err
}

func (f *fakeEngine) Models(
	providerID string,
) []string {
	return f.models[providerID]
}

func (f *fakeEngine) Choices(
	_ context.Context,
) (
	providers []domainagent.Provider,
	err error,
) {
	return f.choices, f.err
}

func newCatalog(
	engine *fakeEngine,
) catalog.Catalog {
	return catalog.New(engine, engine)
}

func TestListServesTheEngineProviders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want []domainagent.Provider
	}{
		{name: "none offered", want: nil},
		{name: "one offered", want: []domainagent.Provider{{ID: "claude"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := newCatalog(&fakeEngine{providers: tc.want}).List(t.Context())

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestReadsMapToTheEngine(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{
		choices: []domainagent.Provider{{ID: "claude", Enabled: true}},
		models:  map[string][]string{"claude": {"opus"}},
	}
	service := newCatalog(engine)

	choices, err := service.Choices(t.Context())

	require.NoError(t, err)
	assert.Equal(t, engine.choices, choices)
	assert.Equal(t, []string{"opus"}, service.Models("claude"))
}

func TestEngineErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(catalog.Catalog) error
	}{
		{name: "list", call: func(c catalog.Catalog) error { _, err := c.List(t.Context()); return err }},
		{name: "choices", call: func(c catalog.Catalog) error { _, err := c.Choices(t.Context()); return err }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, tc.call(newCatalog(&fakeEngine{err: errEngine})), errEngine)
		})
	}
}

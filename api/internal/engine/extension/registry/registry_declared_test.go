package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func registryDecision() registry.Decision {
	return registry.Decision{Client: "test", At: stamp()}
}

func TestTemplate(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	tests := []struct {
		name     string
		id       domain.ExtensionID
		template string
		declared bool
	}{
		{name: "declared", id: gitID, template: "git", declared: true},
		{name: "another declared", id: gitID, template: "gh", declared: true},
		{name: "undeclared name", id: gitID, template: "rm"},
		{name: "unknown extension", id: "other", template: "git"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, declared := e.registry.Template(tt.id, tt.template)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.declared, command.Program == tt.template)
		})
	}
}

func TestTemplateCarriesTheDeclaredLimits(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	command, _ := e.registry.Template(gitID, "git")

	assert.Contains(t, command.DenyArgs, "--upload-pack")
	assert.Equal(t, []string{"core.quotePath=false"}, command.AllowConfig)
	assert.Equal(t, []string{"GIT_OPTIONAL_LOCKS"}, command.Env)
}

func TestOwnsPanel(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	tests := []struct {
		name  string
		id    domain.ExtensionID
		panel string
		owns  bool
	}{
		{name: "ide tab", id: gitID, panel: "review", owns: true},
		{name: "sidebar", id: gitID, panel: "changes", owns: true},
		{name: "modal is not a panel", id: gitID, panel: "discard"},
		{name: "unknown panel", id: gitID, panel: "elsewhere"},
		{name: "another extension", id: "other", panel: "review"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.owns, e.registry.OwnsPanel(tt.id, tt.panel))
		})
	}
}

func TestEventSchema(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	tests := []struct {
		name     string
		id       domain.ExtensionID
		event    string
		declared bool
	}{
		{name: "own emit", id: gitID, event: "git.review-changed", declared: true},
		{name: "not emitted", id: gitID, event: "git.other"},
		{name: "another extension", id: "other", event: "git.review-changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema, declared := e.registry.EventSchema(tt.id, tt.event)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.declared, string(schema) == baseSchema)
		})
	}
}

func TestInstalledListsDeclaredIDsSorted(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	assert.Empty(t, reg.Installed())

	installed(ctx, t, reg, offer("beta"))
	installed(ctx, t, reg, offer("alpha"))

	assert.Equal(t, []domain.ExtensionID{"alpha", "beta"}, reg.Installed())
	require.NoError(t, reg.Remove(ctx, "alpha"))
	assert.Equal(t, []domain.ExtensionID{"beta"}, reg.Installed())
}

func TestEntry(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	given.Entry.Author = "Crowbar"
	installed(ctx, t, reg, given)
	tests := []struct {
		name     string
		id       domain.ExtensionID
		declared bool
		author   string
	}{
		{name: "declared and never enabled", id: "alpha", declared: true, author: "Crowbar"},
		{name: "unknown extension", id: "other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, declared := reg.Entry(tt.id)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.author, entry.Author)
		})
	}
}

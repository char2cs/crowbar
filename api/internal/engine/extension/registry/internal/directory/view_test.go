package directory_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func viewed() *directory.Declarations {
	given := offering("alpha")
	given.Entry.Name = "Alpha"
	given.Entry.Author = "Crowbar"
	given.Entry.Contributions.Settings = []contribution.Setting{{Key: "alpha.compact", Type: "boolean", Scope: "global"}}
	given.Entry.Contributions.IDETabs = []contribution.IDETab{{ID: "review"}}
	given.Entry.Contributions.Sidebars = []contribution.Sidebar{{ID: "changes"}}
	given.Entry.Contributions.Views = []contribution.View{{ID: "inspector"}}
	given.Entry.Contributions.Modals = []contribution.Modal{{ID: "discard"}}
	given.Uses = []string{forge10}
	given.Emits = []contribution.Event{{Name: "alpha.changed", Schema: json.RawMessage(`{"type":"object"}`)}}
	given.Provides = []contribution.Interface{{Ref: forge12, Events: []contribution.Event{{Name: "forge.pr-changed", Schema: json.RawMessage(`{}`)}}}}
	given.Templates = map[string]grant.Template{"git": {Program: "git", DenyArgs: []string{"--upload-pack"}, AllowConfig: []string{"core.quotePath=false"}, Env: []string{"GIT_OPTIONAL_LOCKS"}}}
	held := directory.New()
	held.Hold(given)
	return held
}

func TestTemplate(t *testing.T) {
	tests := []struct {
		name     string
		id       domainextension.ID
		template string
		declared bool
	}{
		{"declared", "alpha", "git", true},
		{"undeclared name", "alpha", "rm", false},
		{"unknown extension", "other", "git", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, declared := viewed().Template(tt.id, tt.template)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.declared, command.Program == tt.template)
		})
	}
}

func TestTemplateCarriesTheDeclaredLimits(t *testing.T) {
	command, _ := viewed().Template("alpha", "git")

	assert.Equal(t, []string{"--upload-pack"}, command.DenyArgs)
	assert.Equal(t, []string{"core.quotePath=false"}, command.AllowConfig)
	assert.Equal(t, []string{"GIT_OPTIONAL_LOCKS"}, command.Env)
}

func TestOwnsPanel(t *testing.T) {
	tests := []struct {
		name  string
		id    domainextension.ID
		panel string
		owns  bool
	}{
		{"ide tab", "alpha", "review", true},
		{"sidebar", "alpha", "changes", true},
		{"view", "alpha", "inspector", true},
		{"modal is not a panel", "alpha", "discard", false},
		{"unknown panel", "alpha", "elsewhere", false},
		{"another extension", "other", "review", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.owns, viewed().OwnsPanel(tt.id, tt.panel))
		})
	}
}

func TestEventSchema(t *testing.T) {
	tests := []struct {
		name     string
		id       domainextension.ID
		event    string
		declared bool
	}{
		{"own emit", "alpha", "alpha.changed", true},
		{"provided event", "alpha", "forge.pr-changed", true},
		{"not emitted", "alpha", "alpha.other", false},
		{"another extension", "other", "alpha.changed", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema, declared := viewed().EventSchema(tt.id, tt.event)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.declared, len(schema) > 0)
		})
	}
}

func TestEntry(t *testing.T) {
	tests := []struct {
		name     string
		id       domainextension.ID
		declared bool
		author   string
	}{
		{"declared and never enabled", "alpha", true, "Crowbar"},
		{"unknown extension", "other", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, declared := viewed().Entry(tt.id)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.author, entry.Author)
		})
	}
}

func TestSettingsAndUsesSurviveUntilForgotten(t *testing.T) {
	held := viewed()

	assert.Equal(t, []contribution.Setting{{Key: "alpha.compact", Type: "boolean", Scope: "global"}}, held.Settings("alpha"))
	assert.Equal(t, []string{forge10}, held.Uses("alpha"))
	held.Forget("alpha")
	assert.Empty(t, held.Settings("alpha"))
	assert.Empty(t, held.Uses("alpha"))
}

type testDisplayAndOnCase struct {
	name    string
	serve   bool
	id      domainextension.ID
	display string
	on      bool
}

func TestDisplayAndOn(t *testing.T) {
	tests := []testDisplayAndOnCase{
		{"an enabled extension", true, "alpha", "Alpha", true},
		{"a disabled extension", false, "alpha", "Alpha", false},
		{"an unknown extension", true, "ghost", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testDisplayAndOnCase) run(
	t *testing.T,
) {
	held := viewed()
	if tt.serve {
		held.Activate("alpha")
	}

	name, enabled := held.Display(tt.id)

	assert.Equal(t, tt.display, name)
	assert.Equal(t, tt.on, enabled)
	assert.Equal(t, tt.on, held.On(tt.id))
}

package directory_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
)

func offering(
	id domainextension.ID,
	refs ...string,
) contribution.Offer {
	provides := make([]contribution.Interface, 0, len(refs))
	for _, ref := range refs {
		provides = append(provides, contribution.Interface{Ref: ref})
	}
	return contribution.Offer{ID: id, Provides: provides}
}

func TestAddHoldsADeclarationThatIsOff(t *testing.T) {
	tests := []struct {
		name  string
		prep  func(held directory.Declarations)
		code  problem.Code
		avail bool
	}{
		{"a new offer", func(directory.Declarations) {}, "", false},
		{"an offer held off is replaced", func(held directory.Declarations) { held.Registering.Hold(offering("alpha"), record.Position{}) }, "", false},
		{"an offer that is served is refused", func(held directory.Declarations) { held.Activating.Serve(offering("alpha"), record.Position{}) }, problem.InvalidArgument, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := directory.New()
			tt.prep(held)

			err := held.Registering.Add(offering("alpha"), record.Position{})

			requireCode(t, err, tt.code)
			declared, ok := held.Looking.Lookup("alpha")
			require.True(t, ok)
			assert.Equal(t, tt.avail, declared.Available)
		})
	}
}

func TestDeclarationLifecycle(t *testing.T) {
	tests := []struct {
		name string
		do   func(held directory.Declarations)
		ok   bool
		on   bool
	}{
		{"hold", func(held directory.Declarations) { held.Registering.Hold(offering("alpha"), record.Position{}) }, true, false},
		{"serve", func(held directory.Declarations) { held.Activating.Serve(offering("alpha"), record.Position{}) }, true, true},
		{"activate", func(held directory.Declarations) {
			held.Registering.Hold(offering("alpha"), record.Position{})
			held.Activating.Activate("alpha")
		}, true, true},
		{"deactivate", func(held directory.Declarations) {
			held.Activating.Serve(offering("alpha"), record.Position{})
			held.Activating.Deactivate("alpha")
		}, true, false},
		{"activate an unknown id", func(held directory.Declarations) { held.Activating.Activate("alpha") }, false, false},
		{"forget", func(held directory.Declarations) {
			held.Activating.Serve(offering("alpha"), record.Position{})
			held.Registering.Forget("alpha")
		}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := directory.New()

			tt.do(held)

			declared, ok := held.Looking.Lookup("alpha")
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.on, declared.Available)
		})
	}
}

func TestInstalledListsDeclaredIDsSorted(t *testing.T) {
	held := directory.New()
	assert.Empty(t, held.Looking.Installed())

	held.Registering.Hold(offering("alpha"), record.Position{})
	held.Registering.Hold(offering("beta"), record.Position{Sequence: 2})
	held.Activating.Serve(offering("zeta"), record.Position{Sequence: 1})
	held.Activating.Serve(offering("git"), record.Position{Sequence: 3, Bundled: true})

	assert.Equal(t, []domainextension.ID{"git", "zeta", "beta", "alpha"}, held.Looking.Installed())
	assert.Negative(t, held.Looking.Compare("zeta", "beta"))
	held.Registering.Forget("zeta")
	assert.Equal(t, []domainextension.ID{"git", "beta", "alpha"}, held.Looking.Installed())
}

func requireCode(
	t *testing.T,
	err error,
	code problem.Code,
) {
	t.Helper()
	if code == "" {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	assert.Equal(t, code, problem.CodeOf(err))
}

func viewed() directory.Declarations {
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
	held.Registering.Hold(given, record.Position{})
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
			command, declared := viewed().Viewing.Template(tt.id, tt.template)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.declared, command.Program == tt.template)
		})
	}
}

func TestTemplateCarriesTheDeclaredLimits(t *testing.T) {
	command, _ := viewed().Viewing.Template("alpha", "git")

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
			assert.Equal(t, tt.owns, viewed().Viewing.OwnsPanel(tt.id, tt.panel))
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
			schema, declared := viewed().Viewing.EventSchema(tt.id, tt.event)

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
			entry, declared := viewed().Reading.Entry(tt.id)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.author, entry.Author)
		})
	}
}

func TestSettingsAndUsesSurviveUntilForgotten(t *testing.T) {
	held := viewed()

	assert.Equal(t, []contribution.Setting{{Key: "alpha.compact", Type: "boolean", Scope: "global"}}, held.Reading.Settings("alpha"))
	assert.Equal(t, []string{forge10}, held.Reading.Uses("alpha"))
	held.Registering.Forget("alpha")
	assert.Empty(t, held.Reading.Settings("alpha"))
	assert.Empty(t, held.Reading.Uses("alpha"))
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
		held.Activating.Activate("alpha")
	}

	name, enabled := held.Showing.Display(tt.id)

	assert.Equal(t, tt.display, name)
	assert.Equal(t, tt.on, enabled)
	assert.Equal(t, tt.on, held.Showing.On(tt.id))
}

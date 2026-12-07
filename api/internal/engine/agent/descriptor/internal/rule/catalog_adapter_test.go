package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestCatalog_AcceptsBothAdapters(t *testing.T) {
	require.NoError(t, rule.Apply(withCatalog(valid())))

	d := withCatalog(valid())
	d.Presentation.SlashCatalog.Completeness = spec.CatalogCompletenessPluginOnly
	d.Presentation.SlashCatalog.Pipeline = spec.CatalogPipelineSpec{
		Adapter:            spec.CatalogAdapterJSONInventoryDetails,
		Command:            []string{"plugin", "list", "--json"},
		RowsPath:           "[]",
		EnabledField:       "enabled",
		IDField:            "id",
		DetailCommand:      []string{"plugin", "details", "{id}"},
		DetailPattern:      `Skills \((?P<items>[^)]*)\)`,
		DetailItemsGroup:   "items",
		DetailSeparator:    ",",
		DetailEmptyPattern: `Skills \(0\)`,
		SourcePattern:      `^(?P<source>[^@]+)`,
		Item:               spec.CatalogItemMapping{Label: "{source}:{name}", InsertText: "/{name} "},
	}
	require.NoError(t, rule.Apply(d))
}

func TestCatalog_RejectsTheBrokenShapes(t *testing.T) {
	inventory := func() spec.CatalogPipelineSpec {
		return spec.CatalogPipelineSpec{
			Adapter:          spec.CatalogAdapterJSONInventoryDetails,
			Command:          []string{"plugin", "list"},
			RowsPath:         "[]",
			EnabledField:     "enabled",
			IDField:          "id",
			DetailCommand:    []string{"plugin", "details", "{id}"},
			DetailPattern:    `(?P<items>x)`,
			DetailItemsGroup: "items",
			DetailSeparator:  ",",
			Item:             spec.CatalogItemMapping{Label: "{name}", InsertText: "/{name} "},
		}
	}
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"unknown completeness",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Completeness = "probably" },
			"unsupported completeness",
		},
		{
			"timeout above the ceiling",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.TimeoutMS = spec.MaxCatalogTimeoutMS + 1 },
			"timeout_ms must be between",
		},
		{
			"negative item cap",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.MaxItems = -1 },
			"max_items must be between",
		},
		{
			"concurrency above the ceiling",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Pipeline.DetailConcurrency = spec.MaxCatalogDetailConcurrency + 1
			},
			"detail_concurrency must be between",
		},
		{
			"empty command",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Command = nil },
			"must be fixed non-empty argv",
		},
		{
			"command with an empty entry",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Command = []string{"debug", ""} },
			"must be fixed non-empty argv",
		},
		{
			"templated command",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Command = []string{"{message}"} },
			"must be fixed argv",
		},
		{
			"command carrying a forbidden flag",
			func(d *spec.Descriptor) {
				d.Spawn.ForbidFlags = []string{"--print"}
				d.Presentation.SlashCatalog.Pipeline.Command = []string{"--print"}
			},
			"forbidden flag",
		},
		{
			"item mapping with no label",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Item.Label = "" },
			"requires label and insert_text",
		},
		{
			"item mapping with no insert text",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Item.InsertText = "" },
			"requires label and insert_text",
		},
		{
			"item mapping with an unknown placeholder",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Item.Label = "{unknown}" },
			"unsupported template",
		},
		{
			"builtin with no name",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Builtins = []spec.CatalogBuiltin{{Name: ""}} },
			"builtins[0].name",
		},
		{
			"builtin name carrying its slash",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Builtins = []spec.CatalogBuiltin{{Name: "/help"}}
			},
			"builtins[0].name",
		},
		{
			"workspace dir climbing out of the workspace",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Workspace = []spec.CatalogWorkspaceDir{{Dir: "../.claude/commands"}}
			},
			"workspace[0].dir",
		},
		{
			"absolute workspace dir",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Workspace = []spec.CatalogWorkspaceDir{{Dir: "/home/x/.claude/commands"}}
			},
			"workspace[0].dir",
		},
		{
			"workspace entry that is a path",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Workspace = []spec.CatalogWorkspaceDir{{Dir: "skills", Entry: "a/SKILL.md"}}
			},
			"workspace[0].entry",
		},
		{
			"unknown adapter",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Adapter = "telepathy" },
			"unsupported adapter",
		},
		{
			"text_section missing a field",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.TextPath = "" },
			"json_text_section pipeline is incomplete",
		},
		{
			"text_section path traversal",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.TextPath = "a..b" },
			"text_path is invalid",
		},
		{
			"text_section item pattern without the name group",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.ItemPattern = `- (\S+)` },
			"named group",
		},
		{
			"text_section item pattern that does not compile",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.ItemPattern = `(?P<name>[` },
			"invalid regex",
		},
		{
			"inventory missing a field",
			func(d *spec.Descriptor) {
				p := inventory()
				p.RowsPath = ""
				d.Presentation.SlashCatalog.Pipeline = p
			},
			"json_inventory_text_detail pipeline is incomplete",
		},
		{
			"inventory detail command without an id slot",
			func(d *spec.Descriptor) {
				p := inventory()
				p.DetailCommand = []string{"plugin", "details"}
				d.Presentation.SlashCatalog.Pipeline = p
			},
			"exactly once",
		},
		{
			"inventory detail command with an extra template",
			func(d *spec.Descriptor) {
				p := inventory()
				p.DetailCommand = []string{"plugin", "{message}", "{id}"}
				d.Presentation.SlashCatalog.Pipeline = p
			},
			"unsupported template",
		},
		{
			"inventory detail command carrying a forbidden flag",
			func(d *spec.Descriptor) {
				d.Spawn.ForbidFlags = []string{"-p"}
				p := inventory()
				p.DetailCommand = []string{"-p", "{id}"}
				d.Presentation.SlashCatalog.Pipeline = p
			},
			"detail_command contains forbidden flag",
		},
		{
			"inventory detail pattern missing its items group",
			func(d *spec.Descriptor) {
				p := inventory()
				p.DetailPattern = `(?P<other>x)`
				d.Presentation.SlashCatalog.Pipeline = p
			},
			"named group",
		},
		{
			"inventory empty pattern that does not compile",
			func(d *spec.Descriptor) {
				p := inventory()
				p.DetailEmptyPattern = `(`
				d.Presentation.SlashCatalog.Pipeline = p
			},
			"detail_empty_pattern",
		},
		{
			"inventory source pattern without the source group",
			func(d *spec.Descriptor) {
				p := inventory()
				p.SourcePattern = `^([^@]+)`
				d.Presentation.SlashCatalog.Pipeline = p
			},
			"source_pattern",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withCatalog(valid())
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestArgv_RejectsEmptyEntriesForbiddenFlagsAndMisplacedIDSlots(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"an empty argv entry",
			func(d *spec.Descriptor) { d.Presentation.SlashCatalog.Pipeline.Command = []string{"debug", ""} },
			"must be fixed non-empty argv",
		},
		{
			"a forbidden flag in a discovery command",
			func(d *spec.Descriptor) {
				d.Spawn.ForbidFlags = []string{"debug"}
			},
			"forbidden flag",
		},
		{
			"a detail command with no id slot",
			func(d *spec.Descriptor) {
				d.Presentation.SlashCatalog.Pipeline = inventoryPipeline([]string{"plugin", "details"})
			},
			"exactly once",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withCatalog(valid())
			tc.mutate(d)

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func inventoryPipeline(detailCommand []string) catalog.PipelineSpec {
	return catalog.PipelineSpec{
		Adapter:          catalog.AdapterJSONInventoryDetails,
		Command:          []string{"plugin", "list"},
		RowsPath:         "[]",
		EnabledField:     "enabled",
		IDField:          "id",
		DetailCommand:    detailCommand,
		DetailPattern:    `(?P<items>x)`,
		DetailItemsGroup: "items",
		DetailSeparator:  ",",
		Item:             catalog.ItemMapping{Label: "{name}", InsertText: "/{name} "},
	}
}

func withCatalog(d *spec.Descriptor) *spec.Descriptor {
	d.Presentation.SlashCatalog = &catalog.SlashCatalogSpec{
		Completeness: catalog.CompletenessComplete,
		Pipeline: catalog.PipelineSpec{
			Adapter:     catalog.AdapterJSONTextSection,
			Command:     []string{"debug", "prompt"},
			TextPath:    "content",
			StartMarker: "<s>",
			EndMarker:   "</s>",
			ItemPattern: `- (?P<name>\S+)`,
			Item:        catalog.ItemMapping{Label: "{name}", InsertText: "/{name} "},
		},
	}
	return d
}

func valid() (d *spec.Descriptor) {
	d = &spec.Descriptor{ID: "probe"}
	d.Spawn.Cmd = "probe-cli"
	d.Spawn.InteractiveRequired = true
	d.Runtime.Hooks.Format = "json"
	d.Events = map[string]event.Spec{
		runtimespec.HookSessionStart: {In: wire.Ref{"SessionStart"}, Map: wire.FieldMap{"session_id": expr.Paths("session_id")}},
		runtimespec.HookTurnStop:     {In: wire.Ref{"Stop"}, Map: wire.FieldMap{"message": expr.Paths("last")}},
	}
	return d
}

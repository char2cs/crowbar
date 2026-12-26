package rule

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/catalog"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/vocabulary"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type Rule interface {
	Name() string

	Check(d *spec.Descriptor) error
}

func All() []Rule {
	return []Rule{
		namedRule{name: "identity", check: runtime.CheckIdentity},
		namedRule{name: "spawn_command", check: runtime.CheckSpawnCommand},
		namedRule{name: "mcp_wire", check: runtime.CheckMCPWire},
		namedRule{name: "prompt_submit", check: prompt.CheckPromptSubmit},
		namedRule{name: "catalog_bounds", check: catalog.CheckCatalogBounds},
		namedRule{name: "catalog_command", check: catalog.CheckCatalogCommand},
		namedRule{name: "catalog_item_mapping", check: catalog.CheckCatalogItemMapping},
		namedRule{name: "catalog_static", check: catalog.CheckCatalogStatic},
		namedRule{name: "catalog_adapter", check: catalog.CheckCatalogAdapter},
		namedRule{name: "telemetry", check: runtime.CheckTelemetry},
		namedRule{name: "selection_strategy", check: selection.CheckSelectionStrategy},
		namedRule{name: "selection_apply", check: selection.CheckSelectionApply},
		namedRule{name: "selection_api_carrier", check: selection.CheckSelectionAPICarrier},
		namedRule{name: "context_channel", check: prompt.CheckContextChannel},
		namedRule{name: "model_catalog", check: model.CheckModelCatalog},
		namedRule{name: "model_discover", check: model.CheckModelDiscover},
		namedRule{name: "model_manifest", check: model.CheckModelManifest},
		namedRule{name: "effort_catalog", check: model.CheckEffortCatalog},
		namedRule{name: "terminal_prompts", check: surface.CheckTerminalPrompts},
		namedRule{name: "terminal_notices", check: surface.CheckTerminalNotices},
		namedRule{name: "injected_prompts", check: prompt.CheckInjectedPrompts},
		namedRule{name: "surfaces", check: surface.CheckSurfaces},
		namedRule{name: "api_transport", check: api.CheckAPITransport},
		namedRule{name: "event_surfaces", check: vocabulary.CheckEventSurfaces},
		namedRule{name: "rich event mappings", check: vocabulary.CheckRichMappings},
	}
}

func Apply(d *spec.Descriptor) error {
	if d == nil {
		return fmt.Errorf("%w: nil descriptor", text.ErrInvalidDescriptor)
	}
	for _, rule := range All() {
		if err := rule.Check(d); err != nil {
			return err
		}
	}
	return nil
}

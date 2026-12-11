package rule

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type Rule interface {
	Name() string

	Check(d *spec.Descriptor) error
}

func All() []Rule {
	return []Rule{
		namedRule{name: "identity", check: checkIdentity},
		namedRule{name: "spawn_command", check: checkSpawnCommand},
		namedRule{name: "mcp_wire", check: checkMCPWire},
		namedRule{name: "prompt_submit", check: checkPromptSubmit},
		namedRule{name: "catalog_bounds", check: checkCatalogBounds},
		namedRule{name: "catalog_command", check: checkCatalogCommand},
		namedRule{name: "catalog_item_mapping", check: checkCatalogItemMapping},
		namedRule{name: "catalog_static", check: checkCatalogStatic},
		namedRule{name: "catalog_adapter", check: checkCatalogAdapter},
		namedRule{name: "telemetry", check: checkTelemetry},
		namedRule{name: "selection_strategy", check: checkSelectionStrategy},
		namedRule{name: "selection_apply", check: checkSelectionApply},
		namedRule{name: "selection_api_carrier", check: checkSelectionAPICarrier},
		namedRule{name: "context_channel", check: checkContextChannel},
		namedRule{name: "model_catalog", check: checkModelCatalog},
		namedRule{name: "model_discover", check: checkModelDiscover},
		namedRule{name: "model_manifest", check: checkModelManifest},
		namedRule{name: "effort_catalog", check: checkEffortCatalog},
		namedRule{name: "terminal_prompts", check: checkTerminalPrompts},
		namedRule{name: "terminal_notices", check: checkTerminalNotices},
		namedRule{name: "injected_prompts", check: checkInjectedPrompts},
		namedRule{name: "surfaces", check: checkSurfaces},
		namedRule{name: "api_transport", check: checkAPITransport},
		namedRule{name: "event_surfaces", check: checkEventSurfaces},
		namedRule{name: "rich event mappings", check: checkRichMappings},
	}
}

func Apply(d *spec.Descriptor) error {
	if d == nil {
		return fmt.Errorf("%w: nil descriptor", ErrInvalidDescriptor)
	}
	for _, rule := range All() {
		if err := rule.Check(d); err != nil {
			return err
		}
	}
	return nil
}

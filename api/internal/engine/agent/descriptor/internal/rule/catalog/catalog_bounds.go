package catalog

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/catalog"
)

func CheckCatalogBounds(d *spec.Descriptor) error {
	sc := d.Presentation.SlashCatalog
	if sc == nil {
		return nil
	}
	if !validCompleteness(sc.Completeness) {
		return text.Invalid(d.ID,
			"presentation.slash_catalog has unsupported completeness %q", sc.Completeness)
	}
	bounds := []struct {
		name  string
		value int
		max   int
	}{
		{"timeout_ms", sc.TimeoutMS, catalog.MaxCatalogTimeoutMS},
		{"max_stdout_bytes", sc.MaxStdoutBytes, catalog.MaxCatalogStdoutBytes},
		{"max_stderr_bytes", sc.MaxStderrBytes, catalog.MaxCatalogStderrBytes},
		{"max_items", sc.MaxItems, catalog.MaxCatalogItems},
		{"pipeline.detail_concurrency", sc.Pipeline.DetailConcurrency, catalog.MaxCatalogDetailConcurrency},
	}
	for _, b := range bounds {
		if b.value < 0 || b.value > b.max {
			return text.Invalid(d.ID,
				"presentation.slash_catalog.%s must be between 0 and %d", b.name, b.max)
		}
	}
	return nil
}

func validCompleteness(completeness catalog.Completeness) bool {
	switch completeness {
	case catalog.CompletenessComplete,
		catalog.CompletenessModelVisible,
		catalog.CompletenessPluginOnly:
		return true
	default:
		return false
	}
}

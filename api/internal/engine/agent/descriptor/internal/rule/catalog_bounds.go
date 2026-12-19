package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkCatalogBounds(d *spec.Descriptor) error {
	sc := d.Presentation.SlashCatalog
	if sc == nil {
		return nil
	}
	if !validCompleteness(sc.Completeness) {
		return invalid(d.ID,
			"presentation.slash_catalog has unsupported completeness %q", sc.Completeness)
	}
	bounds := []struct {
		name  string
		value int
		max   int
	}{
		{"timeout_ms", sc.TimeoutMS, spec.MaxCatalogTimeoutMS},
		{"max_stdout_bytes", sc.MaxStdoutBytes, spec.MaxCatalogStdoutBytes},
		{"max_stderr_bytes", sc.MaxStderrBytes, spec.MaxCatalogStderrBytes},
		{"max_items", sc.MaxItems, spec.MaxCatalogItems},
		{"pipeline.detail_concurrency", sc.Pipeline.DetailConcurrency, spec.MaxCatalogDetailConcurrency},
	}
	for _, b := range bounds {
		if b.value < 0 || b.value > b.max {
			return invalid(d.ID,
				"presentation.slash_catalog.%s must be between 0 and %d", b.name, b.max)
		}
	}
	return nil
}

func validCompleteness(completeness spec.CatalogCompleteness) bool {
	switch completeness {
	case spec.CatalogCompletenessComplete,
		spec.CatalogCompletenessModelVisible,
		spec.CatalogCompletenessPluginOnly:
		return true
	default:
		return false
	}
}

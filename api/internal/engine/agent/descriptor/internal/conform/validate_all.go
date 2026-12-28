package conform

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

func ValidateAll(
	catalog report.Catalog,
	icons *svgicon.Validator,
) (
	reports []report.Summary,
	err error,
) {
	sources, err := catalog.Sources()
	if err != nil {
		return nil, fmt.Errorf("conform: list descriptor sources: %w", err)
	}
	reports = make([]report.Summary, 0, len(sources))
	for _, source := range sources {
		summary := Validate(source.Raw, icons)
		if summary.ID == "" {
			summary.ID = source.ID
		}
		summary.Source = source.Path
		summary.FellBack = fallsBack(catalog, source, summary)
		summary.Custom = catalog.Custom(summary.ID)
		reports = append(reports, summary)
	}
	return reports, nil
}

func fallsBack(
	catalog report.Catalog,
	source report.Source,
	summary report.Summary,
) bool {
	if source.Path == "" || summary.OK() {
		return false
	}
	_, shipped := catalog.EmbeddedSource(source.ID)
	return shipped
}

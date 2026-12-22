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
		report := Validate(source.Raw, icons)
		if report.ID == "" {
			report.ID = source.ID
		}
		report.Source = source.Path
		report.FellBack = fallsBack(catalog, source, report)
		reports = append(reports, report)
	}
	return reports, nil
}

func fallsBack(
	catalog report.Catalog,
	source report.Source,
	report report.Summary,
) bool {
	if source.Path == "" || report.OK() {
		return false
	}
	_, shipped := catalog.EmbeddedSource(source.ID)
	return shipped
}

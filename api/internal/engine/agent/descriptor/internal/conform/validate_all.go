package conform

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
)

func ValidateAll(
	catalog Catalog,
	icons *svgicon.Validator,
) (
	reports []Report,
	err error,
) {
	sources, err := catalog.Sources()
	if err != nil {
		return nil, fmt.Errorf("conform: list descriptor sources: %w", err)
	}
	reports = make([]Report, 0, len(sources))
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
	catalog Catalog,
	source Source,
	report Report,
) bool {
	if source.Path == "" || report.OK() {
		return false
	}
	_, shipped := catalog.EmbeddedSource(source.ID)
	return shipped
}

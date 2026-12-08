package conform

import "fmt"

func ValidateAll(
	catalog Catalog,
	homeDir string,
) (
	reports []Report,
	err error,
) {
	sources, err := catalog.Sources(homeDir)
	if err != nil {
		return nil, fmt.Errorf("conform: list descriptor sources: %w", err)
	}
	reports = make([]Report, 0, len(sources))
	for _, source := range sources {
		report := Validate(source.Raw)
		if report.ID == "" {
			report.ID = source.ID
		}
		report.Source = source.Path
		report.FellBack = fallsBack(catalog, source, report)
		reports = append(reports, report)
	}
	return reports, nil
}

func AcceptOverride(raw []byte) bool {
	return Validate(raw).OK()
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

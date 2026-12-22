package endpoint

const (
	hermesProvider      = "hermes"
	hermesMaxExtensions = 15
)

func Limit(
	providerID string,
	ids []string,
) []string {
	if providerID != hermesProvider {
		return ids
	}
	return ids[:min(len(ids), hermesMaxExtensions)]
}

package real

func Missing(
	home string,
	providers []Provider,
) (
	missing []string,
) {
	for _, provider := range providers {
		if !provider.present(home) {
			missing = append(missing, provider.Name)
		}
	}
	return missing
}

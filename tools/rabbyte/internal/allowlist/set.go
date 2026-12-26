package allowlist

type Set struct {
	entries map[string]bool
}

func (set Set) Allows(
	file string,
	identifier string,
) bool {
	return set.entries[file+entrySeparator+identifier]
}

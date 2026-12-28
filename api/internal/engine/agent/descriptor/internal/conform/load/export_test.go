package load

func RuleEntries() (entries map[string][2]string) {
	entries = map[string][2]string{}
	for name, entry := range loadRules() {
		entries[name] = [2]string{entry.path, entry.hint}
	}
	return entries
}

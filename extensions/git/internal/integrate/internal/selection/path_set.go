package selection

type pathSet map[string]struct{}

func setOf(paths []string) (set pathSet) {
	set = make(pathSet, len(paths))
	for _, path := range paths {
		set[path] = struct{}{}
	}
	return set
}

func (s pathSet) has(path string) bool {
	_, found := s[path]
	return found
}

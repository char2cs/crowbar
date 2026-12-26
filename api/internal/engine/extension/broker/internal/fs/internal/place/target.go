package place

import "path/filepath"

func Match(
	spelled string,
	canonical string,
	clean string,
) (
	matched bool,
	rel string,
) {
	if rel, matched = Within(canonical, clean); matched {
		return true, rel
	}
	rel, matched = Within(filepath.Clean(spelled), clean)
	return matched, rel
}

func Within(
	root string,
	path string,
) (
	rel string,
	inside bool,
) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return "", false
	}
	return rel, filepath.IsLocal(rel)
}

type Target struct {
	Root      string
	Rel       string
	Allocated bool
}

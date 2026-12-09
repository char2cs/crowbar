package decorate

import "path"

func marksOf(entries []Entry) (marks map[string]mark) {
	marks = map[string]mark{}
	for _, entry := range entries {
		if entry.Kind != KindIgnored {
			marks[path.Clean(entry.Path)] = mark{kind: entry.Kind, conflicted: entry.Conflicted}
		}
	}
	for dir, rolled := range rollUp(marks) {
		if _, reported := marks[dir]; !reported {
			marks[dir] = rolled
		}
	}
	return marks
}

func rollUp(marks map[string]mark) (rolled map[string]mark) {
	rolled = map[string]mark{}
	for rel, own := range marks {
		raise(rolled, rel, own)
	}
	return rolled
}

func raise(
	rolled map[string]mark,
	rel string,
	own mark,
) {
	for dir := path.Dir(rel); dir != "." && dir != "/"; dir = path.Dir(dir) {
		if own.rank() >= rolled[dir].rank() {
			rolled[dir] = own
		}
	}
}

package mark

import (
	"path"
	"strings"
)

func Of(entries []Entry) (marks map[string]mark) {
	marks = make(map[string]mark, len(entries))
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
	rolled = make(map[string]mark, len(marks))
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
	for end := strings.LastIndexByte(rel, '/'); end > 0; end = strings.LastIndexByte(rel[:end], '/') {
		dir := rel[:end]
		if own.rank() >= rolled[dir].rank() {
			rolled[dir] = own
		}
	}
}

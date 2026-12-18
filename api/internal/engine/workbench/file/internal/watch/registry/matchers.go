package registry

type Matcher interface {
	MatchFile(absPath string) bool
	MatchDir(absPath string) bool
}

type Matchers interface {
	Skip(
		root string,
		patterns []string,
	) Matcher
}

type MatchersFunc func(
	root string,
	patterns []string,
) Matcher

func (f MatchersFunc) Skip(
	root string,
	patterns []string,
) Matcher {
	return f(root, patterns)
}

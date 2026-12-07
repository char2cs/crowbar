package watch

type Matchers interface {
	Skip(
		root string,
		patterns []string,
	) Matcher
}

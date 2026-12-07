package watch

type Matchers interface {
	Viewer(
		root string,
		patterns []string,
	) Matcher
	Owner(
		root string,
		patterns []string,
	) Matcher
}

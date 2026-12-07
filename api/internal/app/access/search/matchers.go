package search

type Matchers interface {
	Build(sources []Source) Matcher
}

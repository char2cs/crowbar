package guard

type Patterns interface {
	SetIgnorePatterns(
		space string,
		key string,
		patterns []string,
	) error
}

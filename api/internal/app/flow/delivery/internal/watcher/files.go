package watcher

type Files interface {
	Watch(
		path string,
		key string,
		ignoreGlobs []string,
		ignorePatterns []string,
	) error
	Unwatch(
		key string,
	)
}

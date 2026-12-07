package delivery

type WatchFiles interface {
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

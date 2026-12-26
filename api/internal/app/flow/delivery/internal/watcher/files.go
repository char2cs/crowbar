package watcher

type Files interface {
	WatchFolder(
		path string,
		key string,
		ignoreGlobs []string,
		ignorePatterns []string,
	) error
	Unwatch(
		key string,
	)
}

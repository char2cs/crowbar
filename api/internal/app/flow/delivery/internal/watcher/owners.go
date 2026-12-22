package watcher

type Owners interface {
	WatchIgnore(
		owner string,
	) (
		globs []string,
		subscribed bool,
	)
}

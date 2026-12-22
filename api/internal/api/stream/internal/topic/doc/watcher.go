package doc

type Watcher interface {
	WatchFile(
		path string,
	) error
	UnwatchFile(
		path string,
	)
}

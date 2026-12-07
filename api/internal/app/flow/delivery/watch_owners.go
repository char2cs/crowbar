package delivery

type WatchOwners interface {
	WatchIgnore(
		owner string,
	) (
		globs []string,
		subscribed bool,
	)
}

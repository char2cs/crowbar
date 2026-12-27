package origin

type Syncer interface {
	CatchUpAll(space string) error
	CatchUp(
		space string,
		key string,
	) error
	Follow(
		space string,
		thread string,
	) error
}

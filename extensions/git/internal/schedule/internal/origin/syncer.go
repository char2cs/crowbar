package origin

type Syncer interface {
	FetchOrigin(space string) error
	SpaceOpened(space string) error
}

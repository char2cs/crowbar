package repo

type Refresher interface {
	Refresh(
		space string,
		key string,
	) error
}

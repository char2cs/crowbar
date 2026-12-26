package store

type Refresher interface {
	Refresh(
		space string,
		stored ...Entry,
	) error
}

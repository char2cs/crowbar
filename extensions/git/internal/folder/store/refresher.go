package store

type Refresher interface {
	Refresh(
		space string,
		stored Stored,
	) error
}

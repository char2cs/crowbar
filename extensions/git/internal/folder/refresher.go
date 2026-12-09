package folder

type Refresher interface {
	Refresh(
		space string,
		stored Stored,
	) error
}

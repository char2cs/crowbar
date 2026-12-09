package integrate

type Refresher interface {
	Refresh(
		space string,
		key string,
	) error
}

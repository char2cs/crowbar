package pull

type Poller interface {
	Poll(
		space string,
		key string,
	) error
	Sweep(
		space string,
		key string,
	) error
	SweepAll(space string) error
}

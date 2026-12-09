package ignore

type Badges interface {
	Set(
		space string,
		key string,
		badge Badge,
	) error
	Clear(
		space string,
		key string,
	) error
}

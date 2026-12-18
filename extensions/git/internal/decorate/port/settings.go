package port

type Settings interface {
	Get(key string) (
		value string,
		found bool,
	)
}

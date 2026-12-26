package setting

type Reader interface {
	Get(key string) (
		value string,
		found bool,
	)
}

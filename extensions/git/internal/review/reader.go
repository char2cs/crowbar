package review

type Reader interface {
	Get(key string) (
		entry Entry,
		found bool,
		err error,
	)
	List(prefix string) (
		keys []string,
		err error,
	)
}

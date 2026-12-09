package schedule

type Storage interface {
	List(prefix string) (
		keys []string,
		err error,
	)
	Delete(key string) error
}

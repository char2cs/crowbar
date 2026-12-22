package storage

type ScheduleStorage interface {
	List(prefix string) (keys []string, err error)
	Delete(key string) error
}

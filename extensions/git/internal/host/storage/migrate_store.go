package storage

type MigrateStore interface {
	Set(key string, value []byte) error
}

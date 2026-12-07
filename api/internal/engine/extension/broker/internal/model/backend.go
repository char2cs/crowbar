package model

type Backend interface {
	Get(key string) (value string, err error)
	Set(key string, value string) error
	Delete(key string) error
}

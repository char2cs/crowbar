package secret

type Backend interface {
	Get(key string) (value string, err error)
	Set(key, value string) error
	Delete(key string) error
}

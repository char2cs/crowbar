package secret

type Keychain interface {
	Get(extension, name string) (value string, found bool, err error)
	Set(extension, name, value string) error
	Delete(extension, name string) error
	Purge(extension string) error
}

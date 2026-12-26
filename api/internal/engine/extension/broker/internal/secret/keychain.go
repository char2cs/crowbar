package secret

type Keychain interface {
	Available() (available bool, err error)
	Get(extension, name string) (value string, found bool, err error)
	Set(extension, name, value string) error
	Delete(extension, name string) error
}

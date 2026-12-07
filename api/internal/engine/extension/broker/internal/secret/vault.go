package secret

type Vault interface {
	Get(extension string, name string) (value string, found bool, err error)
	Set(extension string, name string, value string) error
	Delete(extension string, name string) error
}

package secret

func New(backend Backend) Keychain {
	return &vault{backend: backend}
}

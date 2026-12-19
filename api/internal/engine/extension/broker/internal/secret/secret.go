package secret

func New(backend Backend) *Keychain {
	return &Keychain{backend: backend}
}

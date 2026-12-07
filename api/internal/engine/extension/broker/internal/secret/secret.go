package secret

func New(backend Backend) Vault {
	return keychain{backend: backend}
}

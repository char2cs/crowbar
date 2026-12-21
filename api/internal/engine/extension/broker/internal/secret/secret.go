package secret

func New(
	backend Backend,
) (
	keychain Keychain,
	purger Purger,
) {
	opened := &vault{backend: backend}
	return opened, opened
}

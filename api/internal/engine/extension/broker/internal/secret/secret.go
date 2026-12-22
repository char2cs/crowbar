package secret

import "log/slog"

func New(
	backend Backend,
	log *slog.Logger,
) (
	keychain Keychain,
	purger Purger,
) {
	opened := &vault{backend: backend, log: log}
	return opened, opened
}

package rejection

import (
	"errors"
)

var ErrNoKeychain = errors.New("secret: no keychain")

var ErrSecretMissing = errors.New("secret: item missing")

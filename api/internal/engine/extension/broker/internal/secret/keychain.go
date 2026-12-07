package secret

import (
	"errors"
	"fmt"
	"strings"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	keyPrefix         = "crowbar.ext."
	keySeparator      = "."
	maxNameLength     = 128
	noKeychainMessage = "no keychain on this host"
	invalidNameReason = "secret name must be 1 to 128 characters of letters, digits, - and _"
)

type keychain struct {
	backend brokermodel.Backend
}

func (k keychain) Get(
	extension string,
	name string,
) (
	value string,
	found bool,
	err error,
) {
	key, err := itemKey(extension, name)
	if err != nil {
		return "", false, err
	}
	value, err = k.backend.Get(key)
	if errors.Is(err, model.ErrSecretMissing) {
		return "", false, nil
	}
	if err != nil {
		return "", false, translate("get", err)
	}
	return value, true, nil
}

func (k keychain) Set(
	extension string,
	name string,
	value string,
) error {
	key, err := itemKey(extension, name)
	if err != nil {
		return err
	}
	return translate("set", k.backend.Set(key, value))
}

func (k keychain) Delete(
	extension string,
	name string,
) error {
	key, err := itemKey(extension, name)
	if err != nil {
		return err
	}
	err = k.backend.Delete(key)
	if errors.Is(err, model.ErrSecretMissing) {
		return nil
	}
	return translate("delete", err)
}

func itemKey(
	extension string,
	name string,
) (
	key string,
	err error,
) {
	if !validName(name) {
		return "", model.Invalid{Reason: invalidNameReason}
	}
	key = keyPrefix + extension + keySeparator + name
	return key, nil
}

func validName(name string) bool {
	if name == "" || len(name) > maxNameLength {
		return false
	}
	return !strings.ContainsFunc(name, func(r rune) bool {
		return !isNameRune(r)
	})
}

func isNameRune(r rune) bool {
	isLetter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	isDigit := r >= '0' && r <= '9'
	return isLetter || isDigit || r == '-' || r == '_'
}

func translate(
	operation string,
	err error,
) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, model.ErrNoKeychain) {
		return model.Unavailable{Reason: noKeychainMessage}
	}
	return fmt.Errorf("secret: %s: %w", operation, err)
}

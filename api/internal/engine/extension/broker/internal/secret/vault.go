package secret

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	keyPrefix         = "crowbar.ext."
	keySeparator      = "."
	maxNameLength     = 128
	nameSeparator     = "\n"
	noKeychainMessage = "no keychain on this host"
	invalidNameReason = "secret name must be 1 to 128 characters of letters, digits, - and _"
)

type vault struct {
	backend Backend
	guard   sync.Mutex
}

func (k *vault) Get(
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

func (k *vault) Set(
	extension string,
	name string,
	value string,
) error {
	key, err := itemKey(extension, name)
	if err != nil {
		return err
	}
	k.guard.Lock()
	defer k.guard.Unlock()
	if err = translate("set", k.backend.Set(key, value)); err != nil {
		return err
	}
	return k.remember(extension, name)
}

func (k *vault) Delete(
	extension string,
	name string,
) error {
	key, err := itemKey(extension, name)
	if err != nil {
		return err
	}
	k.guard.Lock()
	defer k.guard.Unlock()
	err = k.backend.Delete(key)
	if err != nil && !errors.Is(err, model.ErrSecretMissing) {
		return translate("delete", err)
	}
	return k.forget(extension, name)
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

func (k *vault) Purge(
	ctx context.Context,
	id extension.ID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := k.purge(id.String()); err != nil {
		return fmt.Errorf("broker: purge secrets of %s: %w", id, err)
	}
	return nil
}

func (k *vault) purge(
	extension string,
) error {
	k.guard.Lock()
	defer k.guard.Unlock()
	names, err := k.names(extension)
	if errors.Is(err, model.ErrUnavailable) {
		return nil
	}
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(names)+1)
	for _, name := range names {
		failures = append(failures, k.discard(keyPrefix+extension+keySeparator+name))
	}
	failures = append(failures, k.discard(indexKey(extension)))
	return errors.Join(failures...)
}

func (k *vault) discard(
	key string,
) error {
	err := k.backend.Delete(key)
	if errors.Is(err, model.ErrSecretMissing) {
		return nil
	}
	return translate("purge", err)
}

func (k *vault) remember(
	extension string,
	name string,
) error {
	names, err := k.names(extension)
	if err != nil || slices.Contains(names, name) {
		return err
	}
	return k.save(extension, append(names, name))
}

func (k *vault) forget(
	extension string,
	name string,
) error {
	names, err := k.names(extension)
	position := slices.Index(names, name)
	if err != nil || position < 0 {
		return err
	}
	return k.save(extension, slices.Delete(names, position, position+1))
}

func (k *vault) names(
	extension string,
) (
	names []string,
	err error,
) {
	raw, err := k.backend.Get(indexKey(extension))
	if errors.Is(err, model.ErrSecretMissing) {
		return nil, nil
	}
	if err != nil {
		return nil, translate("index", err)
	}
	return strings.Split(raw, nameSeparator), nil
}

func (k *vault) save(
	extension string,
	names []string,
) error {
	if len(names) == 0 {
		return k.discard(indexKey(extension))
	}
	return translate("index", k.backend.Set(indexKey(extension), strings.Join(names, nameSeparator)))
}

func indexKey(
	extension string,
) string {
	return keyPrefix + extension
}

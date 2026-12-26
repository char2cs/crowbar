package secret

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
)

const (
	keyPrefix         = "crowbar.ext."
	probeKey          = "crowbar.probe"
	keySeparator      = "."
	maxNameLength     = 128
	nameSeparator     = "\n"
	noKeychainMessage = "no keychain on this host"
	lockedMessage     = "the system keyring could not be opened; unlock it and try again"
	lockedDebug       = "secret: the keychain answers but would not open"
	invalidNameReason = "secret name must be 1 to 128 characters of letters, digits, - and _"
	uncheckedWarning  = "secret: keychain could not be checked, a secret of the extension may remain"
	keptWarning       = "secret: the secrets of a removed extension could not be erased"
)

type vault struct {
	backend Backend
	log     *slog.Logger
	guard   sync.Mutex
}

func (k *vault) Available() (
	available bool,
	err error,
) {
	_, err = k.backend.Get(probeKey)
	if errors.Is(err, keychain.ErrNoKeychain) {
		return false, nil
	}
	if err != nil && !errors.Is(err, keychain.ErrSecretMissing) {
		k.log.Debug(lockedDebug, slog.String("error", err.Error()))
	}
	return true, nil
}

func (k *vault) Get(
	owner string,
	name string,
) (
	value string,
	found bool,
	err error,
) {
	key, err := itemKey(owner, name)
	if err != nil {
		return "", false, err
	}
	value, err = k.backend.Get(key)
	if errors.Is(err, keychain.ErrSecretMissing) {
		return "", false, nil
	}
	if err != nil {
		return "", false, translate("get", err)
	}
	return value, true, nil
}

func (k *vault) Set(
	owner string,
	name string,
	value string,
) error {
	key, err := itemKey(owner, name)
	if err != nil {
		return err
	}
	k.guard.Lock()
	defer k.guard.Unlock()
	if err = translate("set", k.backend.Set(key, value)); err != nil {
		return err
	}
	return k.remember(owner, name)
}

func (k *vault) Delete(
	owner string,
	name string,
) error {
	key, err := itemKey(owner, name)
	if err != nil {
		return err
	}
	k.guard.Lock()
	defer k.guard.Unlock()
	err = k.backend.Delete(key)
	if err != nil && !errors.Is(err, keychain.ErrSecretMissing) {
		return translate("delete", err)
	}
	return k.forget(owner, name)
}

func itemKey(
	owner string,
	name string,
) (
	key string,
	err error,
) {
	if !validName(name) {
		return "", fault.Invalid{Reason: invalidNameReason}
	}
	key = keyPrefix + owner + keySeparator + name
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
	if errors.Is(err, keychain.ErrNoKeychain) {
		return fault.Unavailable{Reason: noKeychainMessage}
	}
	return fmt.Errorf("secret: %s: %w", operation, fault.Failed{Reason: lockedMessage, Cause: err})
}

func (k *vault) Purge(
	ctx context.Context,
	id extension.ID,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := k.purge(ctx, id.String()); err != nil {
		k.log.WarnContext(ctx, keptWarning, slog.String("extension", id.String()), slog.String("error", err.Error()))
		return notice.SecretsRemain{Extension: id, Entry: indexKey(id.String())}
	}
	return nil
}

func (k *vault) purge(
	ctx context.Context,
	owner string,
) error {
	k.guard.Lock()
	defer k.guard.Unlock()
	names, err := k.names(owner)
	if errors.Is(err, fault.ErrUnavailable) {
		k.log.WarnContext(ctx, uncheckedWarning, slog.String("extension", owner))
		return nil
	}
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(names))
	for _, name := range names {
		failures = append(failures, k.discard(keyPrefix+owner+keySeparator+name))
	}
	if err = errors.Join(failures...); err != nil {
		return err
	}
	return k.discard(indexKey(owner))
}

func (k *vault) discard(
	key string,
) error {
	err := k.backend.Delete(key)
	if errors.Is(err, keychain.ErrSecretMissing) {
		return nil
	}
	return translate("purge", err)
}

func (k *vault) remember(
	owner string,
	name string,
) error {
	names, err := k.names(owner)
	if err != nil || slices.Contains(names, name) {
		return err
	}
	return k.save(owner, append(names, name))
}

func (k *vault) forget(
	owner string,
	name string,
) error {
	names, err := k.names(owner)
	position := slices.Index(names, name)
	if err != nil || position < 0 {
		return err
	}
	return k.save(owner, slices.Delete(names, position, position+1))
}

func (k *vault) names(
	owner string,
) (
	names []string,
	err error,
) {
	raw, err := k.backend.Get(indexKey(owner))
	if errors.Is(err, keychain.ErrSecretMissing) {
		return nil, nil
	}
	if err != nil {
		return nil, translate("index", err)
	}
	return strings.Split(raw, nameSeparator), nil
}

func (k *vault) save(
	owner string,
	names []string,
) error {
	if len(names) == 0 {
		return k.discard(indexKey(owner))
	}
	return translate("index", k.backend.Set(indexKey(owner), strings.Join(names, nameSeparator)))
}

func indexKey(
	owner string,
) string {
	return keyPrefix + owner
}

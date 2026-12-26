package secret

import (
	"errors"
	"os/exec"
	"slices"
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/zalando/go-keyring"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/keychain"
)

const keychainService = "crowbar"

type system struct {
	get    func(service, user string) (string, error)
	set    func(service, user, password string) error
	delete func(service, user string) error
}

func System() Backend {
	return system{get: keyring.Get, set: keyring.Set, delete: keyring.Delete}
}

func (s system) Get(
	key string,
) (
	value string,
	err error,
) {
	value, err = s.get(keychainService, key)
	return value, classify(err)
}

func (s system) Set(
	key string,
	value string,
) error {
	return classify(s.set(keychainService, key, value))
}

func (s system) Delete(key string) error {
	return classify(s.delete(keychainService, key))
}

func classify(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, keyring.ErrNotFound) {
		return keychain.ErrSecretMissing
	}
	if isNoKeychain(err) {
		return keychain.ErrNoKeychain
	}
	return err
}

func isUnserved(err error) bool {
	var reply dbus.Error
	if !errors.As(err, &reply) {
		return false
	}
	names := []string{
		"org.freedesktop.DBus.Error.ServiceUnknown",
		"org.freedesktop.DBus.Error.NameHasNoOwner",
		"org.freedesktop.DBus.Error.NoServer",
		"org.freedesktop.DBus.Error.FileNotFound",
	}
	return slices.Contains(names, reply.Name)
}

func isNoKeychain(err error) bool {
	if errors.Is(err, exec.ErrNotFound) || isUnserved(err) {
		return true
	}
	markers := []string{
		"couldn't determine address of session bus",
		"was not provided by any .service files",
	}
	return slices.ContainsFunc(markers, func(marker string) bool {
		return strings.Contains(err.Error(), marker)
	})
}

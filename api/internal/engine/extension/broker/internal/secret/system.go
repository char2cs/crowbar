package secret

import (
	"errors"
	"slices"
	"strings"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/zalando/go-keyring"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

const keychainService = "crowbar"

type system struct {
	get    func(service string, user string) (string, error)
	set    func(service string, user string, password string) error
	delete func(service string, user string) error
}

func System() brokermodel.Backend {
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
		return rejection.ErrSecretMissing
	}
	if isNoKeychain(err.Error()) {
		return rejection.ErrNoKeychain
	}
	return err
}

func isNoKeychain(message string) bool {
	markers := []string{
		"couldn't determine address of session bus",
		"was not provided by any .service files",
		"org.freedesktop.DBus.Error.ServiceUnknown",
		"org.freedesktop.DBus.Error.NameHasNoOwner",
		"org.freedesktop.DBus.Error.NoServer",
		"org.freedesktop.DBus.Error.FileNotFound",
		"connect: no such file or directory",
		"connect: connection refused",
	}
	return slices.ContainsFunc(markers, func(marker string) bool {
		return strings.Contains(message, marker)
	})
}

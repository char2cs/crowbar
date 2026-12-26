package secret

import (
	"github.com/zalando/go-keyring"
)

type memoryKeyring struct {
	items   map[string]string
	failure error
}

func NewSystem(
	items map[string]string,
	failure error,
) Backend {
	store := memoryKeyring{items: items, failure: failure}
	return system{get: store.get, set: store.set, delete: store.remove}
}

func (m memoryKeyring) get(
	_ string,
	user string,
) (
	string,
	error,
) {
	if m.failure != nil {
		return "", m.failure
	}
	value, ok := m.items[user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return value, nil
}

func (m memoryKeyring) set(
	_ string,
	user string,
	password string,
) error {
	if m.failure != nil {
		return m.failure
	}
	m.items[user] = password
	return nil
}

func (m memoryKeyring) remove(
	_ string,
	user string,
) error {
	if m.failure != nil {
		return m.failure
	}
	if _, ok := m.items[user]; !ok {
		return keyring.ErrNotFound
	}
	delete(m.items, user)
	return nil
}

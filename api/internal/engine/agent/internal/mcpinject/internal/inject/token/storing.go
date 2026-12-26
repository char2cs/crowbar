package token

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"
)

const (
	tokenSeparator = "."
	tokenEntropy   = 32
	retiredOwners  = 64
)

type storing struct {
	mu      sync.Mutex
	entries map[string]entry
	retired []string
}

func NewStore() Store {
	service := &storing{entries: map[string]entry{}}
	return Store{Issuer: service, Verifier: service}
}

func (t *storing) Issue(
	id string,
	owner string,
	servers []string,
) (
	token string,
	err error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.issueLocked(id, owner, servers)
}

func (t *storing) Ensure(
	id string,
	owner string,
	servers []string,
) (
	token string,
	err error,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, issued := t.entries[id]
	if !issued {
		return t.issueLocked(id, owner, servers)
	}
	for _, name := range servers {
		entry.servers[name] = struct{}{}
	}
	return entry.token, nil
}

func (t *storing) issueLocked(
	id string,
	owner string,
	servers []string,
) (
	token string,
	err error,
) {
	secret := make([]byte, tokenEntropy)
	if _, err = rand.Read(secret); err != nil {
		return "", fmt.Errorf("mcpinject: issue token: %w", err)
	}
	token = id + tokenSeparator + base64.RawURLEncoding.EncodeToString(secret)
	allowed := make(map[string]struct{}, len(servers))
	for _, name := range servers {
		allowed[name] = struct{}{}
	}
	t.entries[id] = entry{token: token, owner: owner, servers: allowed}
	return token, nil
}

func (t *storing) Verify(
	token string,
	server string,
) (
	id string,
	err error,
) {
	entry, id, err := t.authenticate(token)
	if err != nil {
		return "", err
	}
	if _, injected := entry.servers[server]; !injected {
		return "", mcpspec.ErrNotFound
	}
	return id, nil
}

func (t *storing) VerifyID(
	token string,
	id string,
) error {
	_, tokenID, err := t.authenticate(token)
	if err != nil {
		return err
	}
	if tokenID != id {
		return mcpspec.ErrUnauthorized
	}
	return nil
}

func (t *storing) authenticate(
	token string,
) (
	found entry,
	id string,
	err error,
) {
	cut := strings.LastIndex(token, tokenSeparator)
	if cut <= 0 {
		return entry{}, "", mcpspec.ErrUnauthorized
	}
	id = token[:cut]
	t.mu.Lock()
	found, known := t.entries[id]
	t.mu.Unlock()
	if !known || subtle.ConstantTimeCompare([]byte(found.token), []byte(token)) != 1 {
		return entry{}, "", mcpspec.ErrUnauthorized
	}
	return found, id, nil
}

func (t *storing) Retire(
	owner string,
) (
	revoked []string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if slices.Contains(t.retired, owner) {
		return nil
	}
	t.retired = append(t.retired, owner)
	if len(t.retired) <= retiredOwners {
		return nil
	}
	revoked = t.revokeLocked(t.retired[0])
	t.retired = slices.Delete(t.retired, 0, 1)
	return revoked
}

func (t *storing) RevokeOwner(
	owner string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.revokeLocked(owner)
}

func (t *storing) revokeLocked(
	owner string,
) (
	revoked []string,
) {
	for id, entry := range t.entries {
		if entry.owner == owner {
			delete(t.entries, id)
			revoked = append(revoked, id)
		}
	}
	return revoked
}

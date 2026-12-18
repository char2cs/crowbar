package token

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject/internal/spec"
)

const (
	tokenSeparator = "."
	tokenEntropy   = 32
)

type Tokens struct {
	mu      sync.Mutex
	entries map[string]tokenEntry
}

func NewTokens() *Tokens {
	return &Tokens{entries: map[string]tokenEntry{}}
}

func (t *Tokens) Issue(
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

func (t *Tokens) Ensure(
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

func (t *Tokens) issueLocked(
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
	t.entries[id] = tokenEntry{token: token, owner: owner, servers: allowed}
	return token, nil
}

func (t *Tokens) Verify(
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
		return "", spec.ErrNotFound
	}
	return id, nil
}

func (t *Tokens) VerifyID(
	token string,
	id string,
) error {
	_, tokenID, err := t.authenticate(token)
	if err != nil {
		return err
	}
	if tokenID != id {
		return spec.ErrUnauthorized
	}
	return nil
}

func (t *Tokens) authenticate(
	token string,
) (
	entry tokenEntry,
	id string,
	err error,
) {
	cut := strings.LastIndex(token, tokenSeparator)
	if cut <= 0 {
		return tokenEntry{}, "", spec.ErrUnauthorized
	}
	id = token[:cut]
	t.mu.Lock()
	entry, known := t.entries[id]
	t.mu.Unlock()
	if !known || subtle.ConstantTimeCompare([]byte(entry.token), []byte(token)) != 1 {
		return tokenEntry{}, "", spec.ErrUnauthorized
	}
	return entry, id, nil
}

func (t *Tokens) RevokeOwner(
	owner string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, entry := range t.entries {
		if entry.owner == owner {
			delete(t.entries, id)
		}
	}
}

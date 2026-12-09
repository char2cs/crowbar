package mcpinject

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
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
	secret := make([]byte, tokenEntropy)
	if _, err = rand.Read(secret); err != nil {
		return "", fmt.Errorf("mcpinject: issue token: %w", err)
	}
	token = id + tokenSeparator + base64.RawURLEncoding.EncodeToString(secret)
	allowed := make(map[string]struct{}, len(servers))
	for _, name := range servers {
		allowed[name] = struct{}{}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.entries[id] = tokenEntry{token: token, owner: owner, servers: allowed}
	return token, nil
}

func (t *Tokens) Token(
	id string,
) (
	token string,
	issued bool,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, issued := t.entries[id]
	return entry.token, issued
}

func (t *Tokens) Allow(
	id string,
	servers []string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	entry, issued := t.entries[id]
	if !issued {
		return
	}
	for _, name := range servers {
		entry.servers[name] = struct{}{}
	}
}

func (t *Tokens) Verify(
	token string,
	server string,
) (
	id string,
	err error,
) {
	cut := strings.LastIndex(token, tokenSeparator)
	if cut <= 0 {
		return "", ErrUnauthorized
	}
	t.mu.Lock()
	entry, known := t.entries[token[:cut]]
	t.mu.Unlock()
	if !known || subtle.ConstantTimeCompare([]byte(entry.token), []byte(token)) != 1 {
		return "", ErrUnauthorized
	}
	if _, injected := entry.servers[server]; !injected {
		return "", ErrNotFound
	}
	return token[:cut], nil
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

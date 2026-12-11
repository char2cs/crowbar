package mcp

import "sync"

type streamRegistry struct {
	mu   sync.Mutex
	open map[string]map[chan []byte]struct{}
}

package readonce

import "sync"

type session struct {
	mu    sync.Mutex
	ended bool
	vals  map[string]*answer
}

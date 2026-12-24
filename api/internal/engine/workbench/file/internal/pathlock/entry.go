package pathlock

import "sync"

type entry struct {
	mu    sync.Mutex
	users int
}

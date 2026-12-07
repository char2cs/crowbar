package terminal

import (
	"sync"
	"time"
)

type Engine struct {
	profileReader ProfileReader
	profileWriter ProfileWriter
	themes        ThemeStore
	renderer      renderer

	regMu   sync.RWMutex
	entries map[string]*sessionEntry
	byOwner map[string]map[string]*sessionEntry

	sessions SessionStore
	home     string
	clock    func() time.Time
	limits   Limits

	reaps reapTracker

	stop         chan struct{}
	stopOnce     sync.Once
	maintDone    chan struct{}
	releaseTicks func()
}

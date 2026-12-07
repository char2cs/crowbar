package terminal

import "sync"

type Engine struct {
	profileReader ProfileReader
	profileWriter ProfileWriter
	themes        ThemeStore
	renderer      renderer

	regMu   sync.RWMutex
	entries map[string]*sessionEntry
	byOwner map[string]map[string]*sessionEntry

	reaps reapTracker
}

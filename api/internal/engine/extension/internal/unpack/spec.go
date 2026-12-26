package unpack

import "time"

type Spec struct {
	ID      string
	Version string
	Wasm    string
	Files   map[string]string
	Memory  uint64
	CPU     map[string]time.Duration
}

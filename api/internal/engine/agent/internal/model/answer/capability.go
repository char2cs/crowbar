package answer

import (
	"slices"
	"time"
)

type Capability struct {
	Wait time.Duration

	Keys []string
}

func (c Capability) Accepts(key string) bool {
	return slices.Contains(c.Keys, key)
}

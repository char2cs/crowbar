package tally

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"

type counts struct {
	failures map[string]int
	reasons  map[string]string
}

func New() Tally {
	return &counts{failures: map[string]int{}, reasons: map[string]string{}}
}

func (c *counts) Add(
	key string,
	reason string,
) (
	broke bool,
) {
	c.failures[key]++
	c.reasons[key] = reason
	return c.failures[key] == ceiling.FailuresInARow
}

func (c *counts) Broken(
	key string,
) bool {
	return c.failures[key] >= ceiling.FailuresInARow
}

func (c *counts) Reasons() (
	broken map[string]string,
) {
	broken = map[string]string{}
	for key, reason := range c.reasons {
		if c.Broken(key) {
			broken[key] = reason
		}
	}
	return broken
}

package planner

import (
	"slices"
	"strings"
)

type stored struct {
	world *World
}

func (s stored) List(prefix string) (
	keys []string,
	err error,
) {
	keys = slices.DeleteFunc(slices.Clone(s.world.Stored), func(key string) bool { return !strings.HasPrefix(key, prefix) })
	return keys, s.world.Failures["list"]
}

func (s stored) Delete(key string) error {
	return s.world.did("delete", key)
}

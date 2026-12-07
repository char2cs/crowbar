package model

import (
	"slices"
	"time"
)

type AnswerCapability struct {
	Wait time.Duration

	Keys []string
}

func (c AnswerCapability) Accepts(key string) bool {
	return slices.Contains(c.Keys, key)
}

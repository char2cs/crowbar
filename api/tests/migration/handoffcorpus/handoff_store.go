package handoffcorpus

import (
	"context"
)

type handoffStore struct {
	records map[string]string
	failOn  string
}

func (s *handoffStore) Put(
	_ context.Context,
	key string,
	value []byte,
) error {
	if key == s.failOn {
		return ErrPut
	}
	s.records[key] = string(value)
	return nil
}

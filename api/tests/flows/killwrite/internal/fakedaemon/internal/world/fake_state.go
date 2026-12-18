package world

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNoSpace = errors.New("fake daemon: no such space")

type FakeState struct {
	Spaces     []*FakeSpace    `json:"spaces"`
	Extensions []FakeExtension `json:"extensions"`
	Serial     int             `json:"serial"`
	Migrated   int             `json:"migrated"`
}

func (s *FakeState) Space(
	id string,
) (
	*FakeSpace,
	error,
) {
	for _, held := range s.Spaces {
		if held.ID == id {
			return held, nil
		}
	}
	return nil, fmt.Errorf("space %q: %w", id, ErrNoSpace)
}

func (s *FakeState) Next(
	prefix string,
) string {
	s.Serial++
	return prefix + strconv.Itoa(s.Serial)
}

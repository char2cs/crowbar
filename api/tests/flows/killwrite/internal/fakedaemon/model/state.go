package model

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNoSpace = errors.New("fake daemon: no such space")

type State struct {
	Spaces     []*Space    `json:"spaces"`
	Extensions []Extension `json:"extensions"`
	Serial     int         `json:"serial"`
	Migrated   int         `json:"migrated"`
}

func (s *State) Space(
	id string,
) (
	*Space,
	error,
) {
	for _, held := range s.Spaces {
		if held.ID == id {
			return held, nil
		}
	}
	return nil, fmt.Errorf("space %q: %w", id, ErrNoSpace)
}

func (s *State) Next(
	prefix string,
) string {
	s.Serial++
	return prefix + strconv.Itoa(s.Serial)
}

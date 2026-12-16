package killwrite_test

import (
	"errors"
	"fmt"
	"strconv"
)

var errNoSpace = errors.New("fake daemon: no such space")

type fakeState struct {
	Spaces     []*fakeSpace    `json:"spaces"`
	Extensions []fakeExtension `json:"extensions"`
	Serial     int             `json:"serial"`
	Migrated   int             `json:"migrated"`
}

func (s *fakeState) space(
	id string,
) (
	*fakeSpace,
	error,
) {
	for _, held := range s.Spaces {
		if held.ID == id {
			return held, nil
		}
	}
	return nil, fmt.Errorf("space %q: %w", id, errNoSpace)
}

func (s *fakeState) next(
	prefix string,
) string {
	s.Serial++
	return prefix + strconv.Itoa(s.Serial)
}

package scenario

import (
	"errors"
	"fmt"
	"slices"
)

var ErrUnknownTag = errors.New("scenario: unknown tag")

type Tag string

const TagReal Tag = "@real"

func knownTags() []Tag {
	return []Tag{TagReal}
}

func (t Tag) Validate() error {
	if slices.Contains(knownTags(), t) {
		return nil
	}
	return fmt.Errorf("validate tag %q: %w", string(t), ErrUnknownTag)
}

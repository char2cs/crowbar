package choice

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

const listSeparator = ","

func parseIDs(
	name string,
	text string,
	fallback []kind.ID,
) (
	ids []kind.ID,
	err error,
) {
	if text == "" {
		return fallback, nil
	}
	for _, item := range strings.Split(text, listSeparator) {
		id := kind.ID(strings.TrimSpace(item))
		if err = id.Validate(); err != nil {
			return nil, fmt.Errorf("setting %s: %w: %w", name, ErrInvalidSetting, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func parseTags(
	name string,
	text string,
) (
	tags []kind.Tag,
	err error,
) {
	if text == "" {
		return nil, nil
	}
	for _, item := range strings.Split(text, listSeparator) {
		tag := kind.Tag(strings.TrimSpace(item))
		if err = tag.Validate(); err != nil {
			return nil, fmt.Errorf("setting %s: %w: %w", name, ErrInvalidSetting, err)
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func (s Settings) Selects(
	declared scenario.Scenario,
) bool {
	idMatches := len(s.IDs) == 0 || slices.Contains(s.IDs, declared.ID)
	tagMatches := len(s.Tags) == 0 || slices.ContainsFunc(declared.Tags, func(tag kind.Tag) bool {
		return slices.Contains(s.Tags, tag)
	})
	return idMatches && tagMatches
}

func (s Settings) Selecting() bool {
	return len(s.IDs) > 0 || len(s.Tags) > 0
}

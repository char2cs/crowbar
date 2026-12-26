package vocabulary

import (
	"fmt"
	"slices"
	"strings"
)

const familySuffix = ".*"

type EventRule struct {
	Direction string   `yaml:"direction"`
	Required  []string `yaml:"required"`
	Optional  []string `yaml:"optional"`
	Extras    []string `yaml:"extras"`
	Replies   []string `yaml:"replies"`
}

func (r EventRule) checkFields(
	providerID string,
	name string,
	fields map[string][]string,
) error {
	for _, req := range r.Required {
		if len(fields[req]) == 0 {
			return fmt.Errorf("%s: event %q must map %q", providerID, name, req)
		}
	}
	for _, got := range sortedKeys(fields) {
		if !r.admits(got) {
			return fmt.Errorf("%s: event %q declares no field %q", providerID, name, got)
		}
	}
	return nil
}

func (r EventRule) admits(field string) bool {
	if slices.Contains(r.Required, field) {
		return true
	}
	return slices.ContainsFunc(r.Optional, func(allowed string) bool {
		return admitsOptional(allowed, field)
	})
}

func admitsOptional(
	allowed string,
	field string,
) bool {
	family, isFamily := strings.CutSuffix(allowed, familySuffix)
	if isFamily {
		return strings.HasPrefix(field, family+".")
	}
	return allowed == field
}

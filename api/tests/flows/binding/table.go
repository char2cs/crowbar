package binding

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

type Table map[string]Route

func ParseTable(
	source []byte,
) (
	table Table,
	err error,
) {
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	decoder.KnownFields(true)
	if err = decoder.Decode(&table); err != nil {
		return nil, fmt.Errorf("parse table: %w", err)
	}
	for action, route := range table {
		if route.Method == "" || route.Path == "" {
			return nil, fmt.Errorf("parse table: action %q: %w", action, ErrIncompleteRoute)
		}
	}
	return table, nil
}

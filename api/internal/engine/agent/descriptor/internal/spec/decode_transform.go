package spec

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const (
	patternKeyCount = 2
	joinKeyCount    = 1
	jsonKeyCount    = 2
)

func decodeTransform(
	node *yaml.Node,
	field string,
) (
	branch mapping.ExprAlternative,
	ok bool,
	err error,
) {
	keys := mappingKeys(node)
	switch {
	case len(keys) == patternKeyCount && keys["from"] != nil && keys["pattern"] != nil:
		branch, err = decodePattern(keys["from"], keys["pattern"], field)
		return branch, true, err
	case len(keys) == joinKeyCount && keys["join"] != nil:
		branch, err = decodeJoin(keys["join"], field)
		return branch, true, err
	case keys["json"] != nil:
		branch, err = decodeJSON(keys["json"], keys["path"], len(keys), field)
		return branch, true, err
	}
	return mapping.ExprAlternative{}, false, nil
}

func mappingKeys(node *yaml.Node) (keys map[string]*yaml.Node) {
	keys = make(map[string]*yaml.Node, len(node.Content)/yamlPairWidth)
	for i := 0; i+1 < len(node.Content); i += yamlPairWidth {
		keys[node.Content[i].Value] = node.Content[i+1]
	}
	return keys
}

func decodePattern(
	from *yaml.Node,
	pattern *yaml.Node,
	field string,
) (
	mapping.ExprAlternative,
	error,
) {
	var path, expression string
	if err := from.Decode(&path); err != nil {
		return mapping.ExprAlternative{}, fmt.Errorf("from: %w", err)
	}
	if err := pattern.Decode(&expression); err != nil {
		return mapping.ExprAlternative{}, fmt.Errorf("pattern: %w", err)
	}
	if err := rejectGlyph([]string{path}, field); err != nil {
		return mapping.ExprAlternative{}, err
	}
	return mapping.Pattern(path, expression)
}

func decodeJSON(
	from *yaml.Node,
	inner *yaml.Node,
	keyCount int,
	field string,
) (
	mapping.ExprAlternative,
	error,
) {
	var path, selector string
	if inner == nil || keyCount != jsonKeyCount {
		return mapping.ExprAlternative{}, errors.New("json: needs exactly a path: to select in the decoded value")
	}
	if err := from.Decode(&path); err != nil {
		return mapping.ExprAlternative{}, fmt.Errorf("json: %w", err)
	}
	if err := inner.Decode(&selector); err != nil {
		return mapping.ExprAlternative{}, fmt.Errorf("path: %w", err)
	}
	return mapping.Decoded(path, selector), rejectGlyph([]string{path, selector}, field)
}

func decodeJoin(
	node *yaml.Node,
	field string,
) (
	mapping.ExprAlternative,
	error,
) {
	var paths []string
	if err := node.Decode(&paths); err != nil {
		return mapping.ExprAlternative{}, fmt.Errorf("join: value must be a list of paths: %w", err)
	}
	if len(paths) == 0 {
		return mapping.ExprAlternative{}, errors.New("join: must name at least one path")
	}
	return mapping.Join(paths...), rejectGlyph(paths, field)
}

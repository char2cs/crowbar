package decode

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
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
	branch expr.Alternative,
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
	return expr.Alternative{}, false, nil
}

func mappingKeys(node *yaml.Node) (keys map[string]*yaml.Node) {
	keys = make(map[string]*yaml.Node, len(node.Content)/YamlPairWidth)
	for i := 0; i+1 < len(node.Content); i += YamlPairWidth {
		keys[node.Content[i].Value] = node.Content[i+1]
	}
	return keys
}

func decodePattern(
	from *yaml.Node,
	pattern *yaml.Node,
	field string,
) (
	expr.Alternative,
	error,
) {
	var path, expression string
	if err := from.Decode(&path); err != nil {
		return expr.Alternative{}, fmt.Errorf("from: %w", err)
	}
	if err := pattern.Decode(&expression); err != nil {
		return expr.Alternative{}, fmt.Errorf("pattern: %w", err)
	}
	if err := RejectGlyph([]string{path}, field); err != nil {
		return expr.Alternative{}, err
	}
	return expr.Pattern(path, expression)
}

func decodeJSON(
	from *yaml.Node,
	inner *yaml.Node,
	keyCount int,
	field string,
) (
	expr.Alternative,
	error,
) {
	var path, selector string
	if inner == nil || keyCount != jsonKeyCount {
		return expr.Alternative{}, errors.New("json: needs exactly a path: to select in the decoded value")
	}
	if err := from.Decode(&path); err != nil {
		return expr.Alternative{}, fmt.Errorf("json: %w", err)
	}
	if err := inner.Decode(&selector); err != nil {
		return expr.Alternative{}, fmt.Errorf("path: %w", err)
	}
	return expr.Decoded(path, selector), RejectGlyph([]string{path, selector}, field)
}

func decodeJoin(
	node *yaml.Node,
	field string,
) (
	expr.Alternative,
	error,
) {
	var paths []string
	if err := node.Decode(&paths); err != nil {
		return expr.Alternative{}, fmt.Errorf("join: value must be a list of paths: %w", err)
	}
	if len(paths) == 0 {
		return expr.Alternative{}, errors.New("join: must name at least one path")
	}
	return expr.Join(paths...), RejectGlyph(paths, field)
}

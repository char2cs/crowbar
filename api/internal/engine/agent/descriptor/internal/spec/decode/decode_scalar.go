package decode

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

const alternationGlyph = "||"

func decodeScalar(
	node *yaml.Node,
	field string,
) (
	value string,
	err error,
) {
	if err = node.Decode(&value); err != nil {
		return "", err
	}
	if strings.Contains(value, alternationGlyph) {
		return "", &AlternationGlyphError{Field: field, Value: value}
	}
	return value, nil
}

func RejectGlyph(
	paths []string,
	field string,
) error {
	for _, path := range paths {
		if strings.Contains(path, alternationGlyph) {
			return &AlternationGlyphError{Field: field, Value: path}
		}
	}
	return nil
}

func operatorList(
	node *yaml.Node,
	operator string,
) (
	*yaml.Node,
	error,
) {
	if len(node.Content) != YamlPairWidth {
		return nil, fmt.Errorf("an operator mapping needs exactly one key, got %d", len(node.Content)/YamlPairWidth)
	}
	if key := node.Content[0].Value; key != operator {
		return nil, fmt.Errorf("unknown operator %q, want %q", key, operator)
	}
	return node.Content[1], nil
}

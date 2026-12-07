package spec

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

const yamlPairWidth = 2

func decodeTable[V any](
	node *yaml.Node,
	decode func(*yaml.Node, string) (V, error),
) (
	out map[string]V,
	err error,
) {
	if node.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("want a mapping, got %v", node.Kind)
	}
	out = make(map[string]V, len(node.Content)/yamlPairWidth)
	for i := 0; i+1 < len(node.Content); i += yamlPairWidth {
		key := node.Content[i].Value
		out[key], err = decode(node.Content[i+1], key)
		if err != nil {
			return nil, keyedError(key, err)
		}
	}
	return out, nil
}

func keyedError(
	key string,
	err error,
) error {
	var glyph *AlternationGlyphError
	if errors.As(err, &glyph) {
		return glyph
	}
	return fmt.Errorf("%q: %w", key, err)
}

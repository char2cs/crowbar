package world

import (
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	mappingStride    = 2
	reasonComplexKey = "a key at line %d is a list or a mapping; keys must be plain text"
)

func checkKeys(node *yaml.Node) error {
	for index, child := range node.Content {
		if isComplexKey(node, index) {
			return refuse.Rejectf(refuse.KeyDocument, reasonComplexKey, child.Line)
		}
		if err := checkKeys(child); err != nil {
			return err
		}
	}
	return nil
}

func isComplexKey(
	parent *yaml.Node,
	index int,
) bool {
	if parent.Kind != yaml.MappingNode || index%mappingStride != 0 {
		return false
	}
	key := parent.Content[index]
	if key.Kind == yaml.AliasNode {
		key = key.Alias
	}
	return key.Kind != yaml.ScalarNode
}

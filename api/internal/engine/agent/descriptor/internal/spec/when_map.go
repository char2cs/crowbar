package spec

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type WhenMap map[string][]string

func (m *WhenMap) UnmarshalYAML(node *yaml.Node) error {
	decoded, err := decodeTable(node, decodeValues)
	if err != nil {
		return fmt.Errorf("spec: when: %w", err)
	}
	*m = decoded
	return nil
}

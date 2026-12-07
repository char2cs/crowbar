package spec

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type FieldMap map[string]mapping.Expr

func (m *FieldMap) UnmarshalYAML(node *yaml.Node) error {
	decoded, err := decodeTable(node, decodeAlternatives)
	if err != nil {
		return fmt.Errorf("spec: map: %w", err)
	}
	*m = decoded
	return nil
}

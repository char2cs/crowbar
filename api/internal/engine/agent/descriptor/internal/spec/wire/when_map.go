package wire

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
)

type WhenMap map[string][]string

func (m *WhenMap) UnmarshalYAML(node *yaml.Node) error {
	decoded, err := decode.Table(node, decode.Values)
	if err != nil {
		return fmt.Errorf("spec: when: %w", err)
	}
	*m = decoded
	return nil
}

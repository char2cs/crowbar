package wire

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
)

type FieldMap map[string]expr.Expr

func (m *FieldMap) UnmarshalYAML(node *yaml.Node) error {
	decoded, err := decode.Table(node, decode.Alternatives)
	if err != nil {
		return fmt.Errorf("spec: map: %w", err)
	}
	*m = decoded
	return nil
}

package invoke

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

type Relink struct {
	Path string `yaml:"path"`
	To   string `yaml:"to"`
}

func (r *Relink) UnmarshalYAML(
	node *yaml.Node,
) error {
	if node.Kind == yaml.ScalarNode {
		return node.Decode(&r.Path)
	}
	type fields Relink
	if err := node.Decode((*fields)(r)); err != nil {
		return fmt.Errorf("relink: %w", err)
	}
	return nil
}

func (r *Relink) Validate() error {
	return kind.RequireText("path", r.Path)
}

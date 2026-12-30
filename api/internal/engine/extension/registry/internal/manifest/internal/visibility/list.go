package visibility

import "gopkg.in/yaml.v3"

type List []string

func (l *List) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*l = List{node.Value}
		return nil
	}
	var words []string
	if err := node.Decode(&words); err != nil {
		return err
	}
	*l = words
	return nil
}

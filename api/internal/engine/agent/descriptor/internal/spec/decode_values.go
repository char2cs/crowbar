package spec

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

const anyOfOperator = "any_of"

func decodeValues(
	node *yaml.Node,
	field string,
) (
	[]string,
	error,
) {
	if node.Kind == yaml.ScalarNode {
		value, err := decodeScalar(node, field)
		return []string{value}, err
	}
	if node.Kind == yaml.MappingNode {
		return decodeAnyOf(node, field)
	}
	return nil, fmt.Errorf("want a string or {%s: [...]}, got %v", anyOfOperator, node.Kind)
}

func decodeAnyOf(
	node *yaml.Node,
	field string,
) (
	values []string,
	err error,
) {
	list, err := operatorList(node, anyOfOperator)
	if err != nil {
		return nil, err
	}
	if err = list.Decode(&values); err != nil {
		return nil, fmt.Errorf("%s: value must be a list of paths: %w", anyOfOperator, err)
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("%s: must name at least one path", anyOfOperator)
	}
	return values, rejectGlyph(values, field)
}

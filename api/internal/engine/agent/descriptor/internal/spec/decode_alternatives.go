package spec

import (
	"errors"
	"fmt"

	"gopkg.in/yaml.v3"
)

const firstPresentOperator = "first_present"

func decodeAlternatives(
	node *yaml.Node,
	field string,
) (
	Expr,
	error,
) {
	if node.Kind == yaml.ScalarNode {
		branch, err := decodeAlternative(node, field)
		return Expr{branch}, err
	}
	if node.Kind == yaml.MappingNode {
		return decodeMappingAlternatives(node, field)
	}
	return nil, fmt.Errorf("want a string or {%s: [...]}, got %v", firstPresentOperator, node.Kind)
}

func decodeMappingAlternatives(
	node *yaml.Node,
	field string,
) (
	Expr,
	error,
) {
	if branch, ok, err := decodeTransform(node, field); ok {
		return Expr{branch}, err
	}
	list, err := operatorList(node, firstPresentOperator)
	if err != nil {
		return nil, err
	}
	return decodeAlternativeList(list, field)
}

func decodeAlternativeList(
	list *yaml.Node,
	field string,
) (
	out Expr,
	err error,
) {
	if list.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%s: value must be a list of paths or transforms", firstPresentOperator)
	}
	if len(list.Content) == 0 {
		return nil, fmt.Errorf("%s: must name at least one path", firstPresentOperator)
	}
	out = make(Expr, len(list.Content))
	for i, item := range list.Content {
		out[i], err = decodeAlternative(item, field)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func decodeAlternative(
	node *yaml.Node,
	field string,
) (
	ExprAlternative,
	error,
) {
	if node.Kind == yaml.ScalarNode {
		path, err := decodeScalar(node, field)
		return Path(path), err
	}
	branch, ok, err := decodeTransform(node, field)
	if !ok && err == nil {
		err = errors.New("an alternative is a path, {from, pattern}, {join: [...]} or {json, path}")
	}
	return branch, err
}

package scenario

import (
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
)

const portPrefix = "port."

func PortReference(
	name string,
) string {
	return portPrefix + name
}

func IsPortReference(
	reference string,
) (
	name string,
	found bool,
) {
	name, found = strings.CutPrefix(reference, portPrefix)
	return name, found && name != "" && !strings.Contains(name, arrange.NamePart)
}

func collectPorts(
	node *yaml.Node,
) (
	names []string,
) {
	if node.Kind == yaml.ScalarNode {
		return textPorts(node.Value)
	}
	for _, child := range node.Content {
		names = append(names, collectPorts(child)...)
	}
	return names
}

func textPorts(
	text string,
) (
	names []string,
) {
	for _, reference := range References(text) {
		name, found := IsPortReference(reference)
		if found {
			names = append(names, name)
		}
	}
	return names
}

func portNames(
	data []byte,
) (
	names []string,
	err error,
) {
	var doc yaml.Node
	if err = yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	for _, root := range doc.Content {
		names = append(names, collectPorts(root)...)
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

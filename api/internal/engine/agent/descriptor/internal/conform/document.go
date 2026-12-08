package conform

import (
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	segmentPattern = `^([^\[\]]*)((?:\[\d+\])*)$`
	indexPattern   = `\[(\d+)\]`
)

type document struct {
	root *yaml.Node
}

func (d document) body() *yaml.Node {
	if d.root == nil {
		return nil
	}
	if d.root.Kind == yaml.DocumentNode && len(d.root.Content) > 0 {
		return d.root.Content[0]
	}
	return d.root
}

func (d document) lookup(path string) *yaml.Node {
	node := d.body()
	for _, segment := range strings.Split(path, ".") {
		node = descend(node, segment)
	}
	return node
}

func (d document) line(path string) int {
	for current := path; current != ""; current = parent(current) {
		if node := d.lookup(current); node != nil {
			return d.keyLine(current, node)
		}
	}
	return 0
}

func (d document) keyLine(
	path string,
	value *yaml.Node,
) int {
	container := d.body()
	if parent(path) != "" {
		container = d.lookup(parent(path))
	}
	if container == nil || container.Kind != yaml.MappingNode {
		return value.Line
	}
	for index := 0; index+1 < len(container.Content); index += 2 {
		if container.Content[index+1] == value {
			return container.Content[index].Line
		}
	}
	return value.Line
}

func (d document) pathAt(line int) string {
	return findLine(d.body(), "", line)
}

func (d document) finding(
	severity Severity,
	rule string,
	path string,
	message string,
	hint string,
) Finding {
	return Finding{Rule: rule, Severity: severity, Path: path, Line: d.line(path), Message: message, Hint: hint}
}

func (d document) errorAt(
	rule string,
	path string,
	message string,
	hint string,
) Finding {
	return d.finding(SeverityError, rule, path, message, hint)
}

func (d document) warningAt(
	rule string,
	path string,
	message string,
	hint string,
) Finding {
	return d.finding(SeverityWarning, rule, path, message, hint)
}

func descend(
	node *yaml.Node,
	segment string,
) *yaml.Node {
	if node == nil {
		return nil
	}
	match := regexp.MustCompile(segmentPattern).FindStringSubmatch(segment)
	if match == nil {
		return nil
	}
	if match[1] != "" {
		node = mapValue(node, match[1])
	}
	for _, index := range regexp.MustCompile(indexPattern).FindAllStringSubmatch(match[2], -1) {
		node = item(node, index[1])
	}
	return node
}

func item(
	node *yaml.Node,
	raw string,
) *yaml.Node {
	position, err := strconv.Atoi(raw)
	if err != nil || node == nil {
		return nil
	}
	if node.Kind != yaml.SequenceNode || position >= len(node.Content) {
		return nil
	}
	return node.Content[position]
}

func mapValue(
	node *yaml.Node,
	key string,
) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(node.Content); index += 2 {
		if node.Content[index].Value == key {
			return node.Content[index+1]
		}
	}
	return nil
}

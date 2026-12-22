package document

import (
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

const (
	segmentPattern = `^([^\[\]]*)((?:\[\d+\])*)$`
	indexPattern   = `\[(\d+)\]`
)

type YAML struct {
	Root *yaml.Node
}

func (d YAML) body() *yaml.Node {
	if d.Root == nil {
		return nil
	}
	if d.Root.Kind == yaml.DocumentNode && len(d.Root.Content) > 0 {
		return d.Root.Content[0]
	}
	return d.Root
}

func (d YAML) Lookup(path string) *yaml.Node {
	node := d.body()
	for _, segment := range strings.Split(path, ".") {
		node = descend(node, segment)
	}
	return node
}

func (d YAML) Line(path string) int {
	for current := path; current != ""; current = parent(current) {
		if node := d.Lookup(current); node != nil {
			return d.keyLine(current, node)
		}
	}
	return 0
}

func (d YAML) keyLine(
	path string,
	value *yaml.Node,
) int {
	container := d.body()
	if parent(path) != "" {
		container = d.Lookup(parent(path))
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

func (d YAML) PathAt(line int) string {
	return findLine(d.body(), "", line)
}

func (d YAML) Finding(
	severity report.Severity,
	rule string,
	path string,
	message string,
	hint string,
) report.Finding {
	return report.Finding{Rule: rule, Severity: severity, Path: path, Line: d.Line(path), Message: message, Hint: hint}
}

func (d YAML) ErrorAt(
	rule string,
	path string,
	message string,
	hint string,
) report.Finding {
	return d.Finding(report.SeverityError, rule, path, message, hint)
}

func (d YAML) WarningAt(
	rule string,
	path string,
	message string,
	hint string,
) report.Finding {
	return d.Finding(report.SeverityWarning, rule, path, message, hint)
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

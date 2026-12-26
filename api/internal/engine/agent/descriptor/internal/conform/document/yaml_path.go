package document

import (
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const linePattern = `line (\d+)`

func findLine(
	node *yaml.Node,
	prefix string,
	line int,
) string {
	if node == nil {
		return ""
	}
	switch node.Kind {
	case yaml.MappingNode:
		return findInMapping(node, prefix, line)
	case yaml.SequenceNode:
		return findInSequence(node, prefix, line)
	case yaml.DocumentNode, yaml.ScalarNode, yaml.AliasNode:
		return ""
	}
	return ""
}

func findInMapping(
	node *yaml.Node,
	prefix string,
	line int,
) string {
	for index := 0; index+1 < len(node.Content); index += 2 {
		key := join(prefix, node.Content[index].Value)
		if node.Content[index].Line == line {
			return key
		}
		if found := findLine(node.Content[index+1], key, line); found != "" {
			return found
		}
	}
	return ""
}

func findInSequence(
	node *yaml.Node,
	prefix string,
	line int,
) string {
	for index, child := range node.Content {
		if found := findLine(child, prefix+"["+strconv.Itoa(index)+"]", line); found != "" {
			return found
		}
	}
	return ""
}

func join(
	prefix string,
	key string,
) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}

func parent(path string) string {
	bracket := strings.LastIndexByte(path, '[')
	dot := strings.LastIndexByte(path, '.')
	if bracket > dot {
		return path[:bracket]
	}
	if dot >= 0 {
		return path[:dot]
	}
	return ""
}

func ErrorLine(message string) int {
	match := regexp.MustCompile(linePattern).FindStringSubmatch(message)
	if match == nil {
		return 0
	}
	line, err := strconv.Atoi(match[1])
	if err != nil {
		return 0
	}
	return line
}

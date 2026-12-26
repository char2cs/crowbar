package stage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"

	"gopkg.in/yaml.v3"
)

const (
	descriptorsDirName = "descriptors"
	descriptorFileMode = 0o600
	idKey              = "id"
	pathSeparator      = "."
)

var (
	ErrDescriptorKey = errors.New("descriptor key not found")
	ErrDescriptorDoc = errors.New("descriptor is not a mapping")
)

type descriptorRecipe struct {
	From   string            `yaml:"from"`
	Set    map[string]string `yaml:"set"`
	Remove []string          `yaml:"remove"`
}

func InstallDescriptors(
	home sandbox.Home,
	sources []string,
) (
	err error,
) {
	if len(sources) == 0 {
		return nil
	}
	dir := filepath.Join(home.Crowbar, descriptorsDirName)
	if err = os.MkdirAll(dir, sandbox.DirMode); err != nil {
		return fmt.Errorf("install descriptors: create %s: %w", dir, err)
	}
	for _, source := range sources {
		id := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
		data, deriveErr := deriveDescriptor(source, id)
		if deriveErr != nil {
			return fmt.Errorf("install descriptors: %w", deriveErr)
		}
		target := filepath.Join(dir, id+filepath.Ext(source))
		if err = os.WriteFile(target, data, descriptorFileMode); err != nil {
			return fmt.Errorf("install descriptors: write %s: %w", target, err)
		}
	}
	return nil
}

func deriveDescriptor(
	source string,
	id string,
) (
	data []byte,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(source))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", source, err)
	}
	var recipe descriptorRecipe
	if err = yaml.Unmarshal(raw, &recipe); err != nil {
		return nil, fmt.Errorf("parse %s: %w", source, err)
	}
	basePath := filepath.Join(filepath.Dir(source), recipe.From)
	base, err := os.ReadFile(filepath.Clean(basePath))
	if err != nil {
		return nil, fmt.Errorf("read base %s: %w", basePath, err)
	}
	var document yaml.Node
	if err = yaml.Unmarshal(base, &document); err != nil {
		return nil, fmt.Errorf("parse base %s: %w", basePath, err)
	}
	if len(document.Content) == 0 || document.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("base %s: %w", basePath, ErrDescriptorDoc)
	}
	root := document.Content[0]
	if err = setScalars(root, recipe.Set, id); err != nil {
		return nil, err
	}
	for _, path := range recipe.Remove {
		if err = removePath(root, strings.Split(path, pathSeparator)); err != nil {
			return nil, fmt.Errorf("remove %s: %w", path, err)
		}
	}
	data, err = yaml.Marshal(&document)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", id, err)
	}
	return data, nil
}

func setScalars(
	root *yaml.Node,
	values map[string]string,
	id string,
) error {
	merged := map[string]string{idKey: id}
	for key, value := range values {
		merged[key] = value
	}
	for key, value := range merged {
		node := lookupPath(root, strings.Split(key, "."))
		if node == nil {
			return fmt.Errorf("set %s: %w", key, ErrDescriptorKey)
		}
		node.Value = value
	}
	return nil
}

func lookup(
	mapping *yaml.Node,
	key string,
) *yaml.Node {
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value == key {
			return mapping.Content[index+1]
		}
	}
	return nil
}

func lookupPath(
	mapping *yaml.Node,
	path []string,
) *yaml.Node {
	node := lookup(mapping, path[0])
	if node == nil || len(path) == 1 {
		return node
	}
	return lookupPath(node, path[1:])
}

func removePath(
	mapping *yaml.Node,
	path []string,
) error {
	if mapping.Kind != yaml.MappingNode {
		return ErrDescriptorDoc
	}
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		if mapping.Content[index].Value != path[0] {
			continue
		}
		if len(path) == 1 {
			mapping.Content = append(mapping.Content[:index], mapping.Content[index+2:]...)
			return nil
		}
		return removePath(mapping.Content[index+1], path[1:])
	}
	return ErrDescriptorKey
}

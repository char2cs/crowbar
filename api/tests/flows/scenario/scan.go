package scenario

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

const (
	keyGiven       = "given"
	keyWhen        = "when"
	keyCapture     = "capture"
	keyVersions    = "versions"
	keyThen        = "then"
	keyStore       = "store"
	keyDatabase    = "db"
	internalMarker = "internal/"
	databaseSuffix = ".db"
	pairWidth      = 2
)

var (
	ErrStepInGiven    = errors.New("scenario: given may hold fixtures only, found a step")
	ErrStoreInThen    = errors.New("scenario: then may not read the store")
	ErrInternalInThen = errors.New("scenario: then may not reach into internal")
)

func forbiddenThenNames() []string {
	return []string{keyStore, keyDatabase}
}

func scan(data []byte) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("scan: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if err := scanGiven(section(root, keyGiven)); err != nil {
		return err
	}
	return scanThen(section(root, keyThen))
}

func section(
	root *yaml.Node,
	name string,
) *yaml.Node {
	for index := 0; index+1 < len(root.Content); index += pairWidth {
		if root.Content[index].Value == name {
			return root.Content[index+1]
		}
	}
	return nil
}

func mappingKeys(node *yaml.Node) (keys []*yaml.Node) {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index < len(node.Content); index += pairWidth {
		keys = append(keys, node.Content[index])
	}
	return keys
}

func stepNames() (names []string) {
	for _, candidate := range (script.Step{}).Members() {
		names = append(names, candidate.Name)
	}
	return names
}

func scanGiven(node *yaml.Node) error {
	if node == nil {
		return nil
	}
	names := stepNames()
	for _, item := range node.Content {
		if err := rejectStepKeys(item, names); err != nil {
			return err
		}
	}
	return nil
}

func rejectStepKeys(
	item *yaml.Node,
	names []string,
) error {
	for _, key := range mappingKeys(item) {
		if slices.Contains(names, key.Value) {
			return fmt.Errorf("scan given: %q: %w", key.Value, ErrStepInGiven)
		}
	}
	return nil
}

func scanThen(node *yaml.Node) error {
	if node == nil {
		return nil
	}
	if err := checkThenNode(node); err != nil {
		return err
	}
	for _, child := range node.Content {
		if err := scanThen(child); err != nil {
			return err
		}
	}
	return nil
}

func checkThenNode(node *yaml.Node) error {
	for _, key := range mappingKeys(node) {
		if slices.Contains(forbiddenThenNames(), key.Value) {
			return fmt.Errorf("scan then: %q: %w", key.Value, ErrStoreInThen)
		}
	}
	if node.Kind != yaml.ScalarNode {
		return nil
	}
	if strings.Contains(node.Value, internalMarker) {
		return fmt.Errorf("scan then: %q: %w", node.Value, ErrInternalInThen)
	}
	if strings.HasSuffix(node.Value, databaseSuffix) {
		return fmt.Errorf("scan then: %q: %w", node.Value, ErrStoreInThen)
	}
	return nil
}

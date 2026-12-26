package scenario

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

const (
	referenceOpen  = "${"
	referenceClose = "}"
	fixturePrefix  = "fixture."
	vocabulary     = "workdir, space.<name>.path, space.<name>.id, repo.<name>.path, host.<name>.url, host.<name>.code, fixture.<path>, port.<name>, or a capture from an earlier step"
)

var ErrUnknownReference = errors.New("scenario: unknown reference")

func References(
	text string,
) (
	names []string,
) {
	for {
		_, rest, found := strings.Cut(text, referenceOpen)
		if !found {
			return names
		}
		name, after, closed := strings.Cut(rest, referenceClose)
		if !closed {
			return names
		}
		names = append(names, name)
		text = after
	}
}

func Reference(
	name string,
) string {
	return referenceOpen + name + referenceClose
}

func IsFixtureReference(
	name string,
) (
	relative string,
	found bool,
) {
	relative, found = strings.CutPrefix(name, fixturePrefix)
	return relative, found && fs.ValidPath(relative) && relative != "."
}

func checkReferences(
	data []byte,
	parsed Scenario,
) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("check references: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	known := parsed.referenceNames()
	if err := checkWhen(section(root, keyWhen), known); err != nil {
		return err
	}
	then := section(root, keyThen)
	if then == nil {
		return nil
	}
	return checkNode(then, known)
}

func checkWhen(
	when *yaml.Node,
	known map[string]struct{},
) error {
	if when == nil {
		return nil
	}
	for _, item := range when.Content {
		if err := checkNode(item, known); err != nil {
			return err
		}
		addCaptures(item, known)
	}
	return nil
}

func addCaptures(
	step *yaml.Node,
	known map[string]struct{},
) {
	addCaptureKeys(section(step, keyCapture), known)
	versions := section(step, keyVersions)
	if versions == nil {
		return
	}
	for index := 1; index < len(versions.Content); index += pairWidth {
		addCaptureKeys(section(versions.Content[index], keyCapture), known)
	}
}

func addCaptureKeys(
	captured *yaml.Node,
	known map[string]struct{},
) {
	if captured == nil {
		return
	}
	for _, key := range mappingKeys(captured) {
		known[key.Value] = struct{}{}
	}
}

func checkNode(
	node *yaml.Node,
	known map[string]struct{},
) error {
	if node.Kind == yaml.ScalarNode {
		return checkText(node.Value, known)
	}
	for _, child := range node.Content {
		if err := checkNode(child, known); err != nil {
			return err
		}
	}
	return nil
}

func checkText(
	text string,
	known map[string]struct{},
) error {
	for _, name := range References(text) {
		if _, declared := known[name]; declared {
			continue
		}
		if _, isFixture := IsFixtureReference(name); isFixture {
			continue
		}
		if _, isPort := IsPortReference(name); isPort {
			continue
		}
		return fmt.Errorf("check reference %q, allowed %s: %w", name, vocabulary, ErrUnknownReference)
	}
	return nil
}

func (s Scenario) referenceNames() (known map[string]struct{}) {
	known = map[string]struct{}{kind.WorkdirName: {}}
	for _, fixture := range s.Given {
		for _, name := range fixture.ReferenceNames() {
			known[name] = struct{}{}
		}
	}
	return known
}

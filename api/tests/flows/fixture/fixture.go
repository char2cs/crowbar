package fixture

import (
	"fmt"
	"io/fs"
	"path"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

const (
	ProvidersDir     = "providers"
	SpacesDir        = "spaces"
	DescriptorsDir   = "descriptors"
	ScriptSuffix     = ".yaml"
	hangFixture      = "hang"
	providerNeeded   = "provider "
	spaceNeeded      = "space "
	descriptorNeeded = "descriptor "
	labelFormat      = "%s: %s"
	scenarioGlob     = "*/*" + ScriptSuffix
)

func ProviderScript(
	name string,
) string {
	return path.Join(ProvidersDir, name+ScriptSuffix)
}

func DescriptorFile(
	name string,
) string {
	return path.Join(DescriptorsDir, name+ScriptSuffix)
}

func SpaceDir(
	name string,
) string {
	return path.Join(SpacesDir, name)
}

func Missing(
	fixtures fs.FS,
	scenarios fs.FS,
) (
	missing []string,
	err error,
) {
	names, err := fs.Glob(scenarios, scenarioGlob)
	if err != nil {
		return nil, fmt.Errorf("missing fixtures: list scenarios: %w", err)
	}
	for _, name := range names {
		declared, readErr := read(scenarios, name)
		if readErr != nil {
			return nil, readErr
		}
		missing = append(missing, absent(fixtures, declared)...)
	}
	return missing, nil
}

func absent(
	fixtures fs.FS,
	declared scenario.Scenario,
) (
	missing []string,
) {
	for _, wanted := range needsOf(declared) {
		if !exists(fixtures, wanted.location) {
			missing = append(missing, fmt.Sprintf(labelFormat, declared.ID, wanted.label))
		}
	}
	return missing
}

func read(
	scenarios fs.FS,
	name string,
) (
	declared scenario.Scenario,
	err error,
) {
	data, err := fs.ReadFile(scenarios, name)
	if err != nil {
		return scenario.Scenario{}, fmt.Errorf("read scenario %s: %w", name, err)
	}
	if err = yaml.Unmarshal(data, &declared); err != nil {
		return scenario.Scenario{}, fmt.Errorf("parse scenario %s: %w", name, err)
	}
	return declared, nil
}

func exists(
	root fs.FS,
	name string,
) bool {
	_, err := fs.Stat(root, name)
	return err == nil
}

func needsOf(
	s scenario.Scenario,
) (
	needs []need,
) {
	for _, fixture := range s.Given {
		if fixture.Provider != "" {
			needs = append(needs, providerNeed(fixture.Provider))
		}
		if fixture.Descriptor != "" {
			needs = append(needs, need{label: descriptorNeeded + fixture.Descriptor, location: DescriptorFile(fixture.Descriptor)})
		}
		if fixture.Space != "" {
			needs = append(needs, need{label: spaceNeeded + fixture.Space, location: SpaceDir(fixture.Space)})
		}
	}
	if slices.Contains(s.Variants, condition.VariantProviderHang) {
		needs = append(needs, providerNeed(hangFixture))
	}
	return needs
}

func providerNeed(
	name string,
) need {
	return need{label: providerNeeded + name, location: ProviderScript(name)}
}

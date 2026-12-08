package fixture

import (
	"fmt"
	"io/fs"
	"path"
	"slices"

	"gopkg.in/yaml.v3"
)

const (
	providersDir   = "providers"
	spacesDir      = "spaces"
	scriptSuffix   = ".yaml"
	scenarioGlob   = "*/*" + scriptSuffix
	hangFixture    = "hang"
	providerHang   = "provider-hang"
	providerNeeded = "provider "
	spaceNeeded    = "space "
)

func Missing(
	fixtures fs.FS,
	scenarios fs.FS,
) (
	missing []string,
	err error,
) {
	names, err := fs.Glob(scenarios, scenarioGlob)
	if err != nil {
		return nil, fmt.Errorf("list scenarios: %w", err)
	}
	for _, name := range names {
		found, readErr := missingFor(fixtures, scenarios, name)
		if readErr != nil {
			return nil, readErr
		}
		missing = append(missing, found...)
	}
	return missing, nil
}

func missingFor(
	fixtures fs.FS,
	scenarios fs.FS,
	name string,
) (
	missing []string,
	err error,
) {
	declared, err := read(scenarios, name)
	if err != nil {
		return nil, err
	}
	for _, wanted := range needsOf(declared) {
		if !exists(fixtures, wanted.location) {
			missing = append(missing, path.Base(name)+": "+wanted.label)
		}
	}
	return missing, nil
}

func exists(
	root fs.FS,
	name string,
) bool {
	_, err := fs.Stat(root, name)
	return err == nil
}

func needsOf(
	d declaration,
) (
	needs []need,
) {
	for _, fixture := range d.Given {
		if fixture.Provider != "" {
			needs = append(needs, providerNeed(fixture.Provider))
		}
		if fixture.Space != "" {
			needs = append(needs, need{label: spaceNeeded + fixture.Space, location: path.Join(spacesDir, fixture.Space)})
		}
	}
	if slices.Contains(d.Variants, providerHang) {
		needs = append(needs, providerNeed(hangFixture))
	}
	return needs
}

func providerNeed(
	name string,
) need {
	return need{label: providerNeeded + name, location: path.Join(providersDir, name+scriptSuffix)}
}

func read(
	scenarios fs.FS,
	name string,
) (
	declared declaration,
	err error,
) {
	data, err := fs.ReadFile(scenarios, name)
	if err != nil {
		return declaration{}, fmt.Errorf("read scenario %s: %w", name, err)
	}
	if err = yaml.Unmarshal(data, &declared); err != nil {
		return declaration{}, fmt.Errorf("parse scenario %s: %w", name, err)
	}
	return declared, nil
}

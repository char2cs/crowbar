package registry

import (
	"fmt"
	"io/fs"
	"path"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

const (
	scenarioExtension = ".yaml"
	testdataDir       = "testdata"
)

type Scenarios map[kind.ID]scenario.Scenario

func LoadScenarios(
	fsys fs.FS,
) (
	loaded Scenarios,
	err error,
) {
	loaded = Scenarios{}
	err = fs.WalkDir(fsys, ".", func(
		name string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() && entry.Name() == testdataDir {
			return fs.SkipDir
		}
		if entry.IsDir() || path.Ext(name) != scenarioExtension {
			return nil
		}
		parsed, loadErr := scenario.Load(fsys, name)
		if loadErr != nil {
			return loadErr
		}
		loaded[parsed.ID] = parsed
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load scenarios: %w", err)
	}
	return loaded, nil
}

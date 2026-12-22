package usage

import (
	"fmt"
	"maps"
)

func Dictated(paths []string) (
	params map[Position]struct{},
	err error,
) {
	modules, err := modulesOf(paths)
	if err != nil {
		return nil, fmt.Errorf("find modules: %w", err)
	}
	params = map[Position]struct{}{}
	for _, owner := range modules {
		found, err := dictatedIn(owner)
		if err != nil {
			return nil, fmt.Errorf("module %s: %w", owner.path, err)
		}
		maps.Copy(params, found)
	}
	return params, nil
}

func dictatedIn(owner module) (
	params map[Position]struct{},
	err error,
) {
	loaded, err := owner.load()
	if err != nil {
		return nil, fmt.Errorf("load: %w", err)
	}
	unchecked, err := uncheckedReferences(owner, loaded)
	if err != nil {
		return nil, fmt.Errorf("unchecked files: %w", err)
	}
	record := newDictation(owner)
	for _, pkg := range loaded {
		record.observe(pkg)
	}
	return record.params(loaded, unchecked), nil
}

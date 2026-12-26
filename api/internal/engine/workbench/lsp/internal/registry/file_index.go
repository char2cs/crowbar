package registry

import "path/filepath"

type fileIndex map[string]ServerSpec

func (index fileIndex) ForFile(
	path string,
) (
	spec ServerSpec,
	ok bool,
) {
	ext := filepath.Ext(path)
	if ext == "" {
		return ServerSpec{}, false
	}
	spec, ok = index[ext]
	return spec, ok
}

func (index fileIndex) applyOverrides(
	overrides map[string]ServerSpec,
) {
	for key, spec := range overrides {
		extensions := spec.Extensions
		if len(extensions) == 0 {
			extensions = []string{key}
		}
		for _, ext := range extensions {
			index[ext] = spec
		}
	}
}

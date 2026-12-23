package setting

import "github.com/char2cs/crowbar/extensions/git/internal/host/handover"

type importedReader struct {
	imports Imports
}

func New(imports Imports) Reader {
	return importedReader{imports: imports}
}

func (r importedReader) Get(key string) (
	value string,
	found bool,
) {
	stored := r.imports.Get(key)
	present := handover.Optional(r.imports.Release, stored)
	if present == nil {
		return "", false
	}
	return *present, true
}

package setting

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
	present := stored.Some()
	if present == nil {
		return "", false
	}
	return string(*present), true
}

package setting

type Reader struct {
	imports Imports
}

func New(imports Imports) Reader {
	return Reader{imports: imports}
}

func (r Reader) Get(key string) (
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

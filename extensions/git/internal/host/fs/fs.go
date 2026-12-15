package fs

func New(imports Imports) Files {
	return port{imports: imports}
}

package ignore

type ignoreLayer struct {
	base     string
	patterns []ignorePattern
}

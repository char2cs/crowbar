package diff

type Reader struct {
	git      Git
	counts   cache[map[string]count]
	outlines cache[[]FileOutline]
}

func New(git Git) *Reader {
	return &Reader{git: git}
}

package mergedisk

type Look interface {
	Exists(
		dir string,
		name string,
	) bool
	RequireClean(dir string)
}

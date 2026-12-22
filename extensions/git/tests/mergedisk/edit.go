package mergedisk

type Edit interface {
	In(
		dir string,
		args ...string,
	) string
	Write(
		dir string,
		name string,
		content string,
	)
	Commit(
		dir string,
		name string,
		content string,
	)
}

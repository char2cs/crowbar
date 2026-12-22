package folderport

type FoldersPaths interface {
	EvalSymlinks(
		path string,
	) (
		resolved string,
		err error,
	)

	Readlink(
		path string,
	) (
		target string,
		err error,
	)
	Exists(
		path string,
	) bool
}

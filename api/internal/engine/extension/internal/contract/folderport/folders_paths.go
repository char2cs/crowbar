package folderport

type FoldersPaths interface {
	EvalSymlinks(
		path string,
	) (
		resolved string,
		err error,
	)

	Exists(
		path string,
	) bool
}

package dependency

import "io/fs"

type Files interface {
	Exists(
		path string,
	) (
		bool,
		error,
	)
	Stat(
		name string,
	) (
		fs.FileInfo,
		error,
	)
	Resolve(
		path string,
	) (
		resolved string,
		err error,
	)
}

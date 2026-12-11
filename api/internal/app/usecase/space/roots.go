package space

import "io/fs"

type Roots interface {
	Stat(
		name string,
	) (
		fs.FileInfo,
		error,
	)
}

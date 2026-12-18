package compilecache

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var ErrInvalidKey = problem.New(problem.InvalidArgument, "compile cache key is not a sha256 digest")

type Cache interface {
	Get(
		sha string,
		runtimeVersion string,
	) (
		code []byte,
		hit bool,
		err error,
	)
	Put(
		sha string,
		runtimeVersion string,
		code []byte,
	) (
		err error,
	)
	Entries() (
		count int,
		err error,
	)
}

func New(dir string) (cache Cache) {
	return &diskCache{dir: dir}
}

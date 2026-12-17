package migrate

import (
	"archive/tar"
)

type archiver struct {
	tw    *tar.Writer
	sums  digests
	bytes int64
}

package archive

import (
	"archive/tar"
)

type Archiver struct {
	tw    *tar.Writer
	sums  Digests
	bytes int64
}

func (a *Archiver) Sums() Digests {
	return a.sums
}

func (a *Archiver) Bytes() int64 {
	return a.bytes
}

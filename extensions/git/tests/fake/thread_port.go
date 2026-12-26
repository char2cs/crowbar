package fake

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	fakethread "github.com/char2cs/crowbar/extensions/git/tests/fake/thread"
)

func NewThreadPort(dir string) (
	writer thread.Writer,
	reader thread.Reader,
	mover thread.Mover,
	host *Host,
) {
	host = NewHost(dir)
	writer, reader, mover = thread.New(fakethread.Table(host.Threads))
	return writer, reader, mover, host
}

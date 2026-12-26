package fake

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

type unobserved struct{}

func (unobserved) Written(spec.Folder) {}

func NewFolderPort(dir string) (
	reader folder.Reader,
	writer folder.Writer,
	reviser folder.Reviser,
	host *Host,
) {
	host = NewHost(dir)
	reader, writer, reviser = folder.New(fakefolder.Table(host.Folders), unobserved{})
	return reader, writer, reviser, host
}

package held

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Folders struct {
	source folder.Reader
	listed map[string][]spec.Folder
}

func New(source folder.Reader) *Folders {
	return &Folders{source: source, listed: map[string][]spec.Folder{}}
}

func (h *Folders) List(spaceID string) (
	folders []spec.Folder,
	err error,
) {
	if known, held := h.listed[spaceID]; held {
		return known, nil
	}
	return h.read(h.source, spaceID)
}

func (h *Folders) Watch(source folder.Reader) folder.Reader {
	return watched{Reader: source, folders: h}
}

func (h *Folders) Release() {
	clear(h.listed)
}

func (h *Folders) read(
	source folder.Reader,
	spaceID string,
) (
	folders []spec.Folder,
	err error,
) {
	folders, err = source.List(spaceID)
	if err == nil {
		h.listed[spaceID] = folders
	}
	return folders, err
}

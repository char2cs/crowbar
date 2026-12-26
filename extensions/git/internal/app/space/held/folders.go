package held

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Folders struct {
	source folder.Reader
	listed map[string][]spec.Folder
	hooks  []func()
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

func (h *Folders) WatchWriter(source folder.Writer) folder.Writer {
	return watchedWriter{Writer: source, folders: h}
}

func (h *Folders) WatchReviser(source folder.Reviser) folder.Reviser {
	return watchedReviser{Reviser: source, folders: h}
}

func (h *Folders) OnMove(hook func()) {
	h.hooks = append(h.hooks, hook)
}

func (h *Folders) drop(spaceID string) {
	delete(h.listed, spaceID)
}

func (h *Folders) moved(spaceID string) {
	h.drop(spaceID)
	for _, hook := range h.hooks {
		hook()
	}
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

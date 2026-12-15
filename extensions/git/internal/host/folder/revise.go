package folder

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const missingFolder = "no folder with key "

func (p *Port) SetState(
	space string,
	key string,
	state State,
) error {
	folder, err := p.find(space, key)
	if err != nil {
		return fmt.Errorf("folder: set state of %s: %w", key, err)
	}
	folder.Spec.State = state
	return p.write(folder)
}

func (p *Port) Move(
	space string,
	key string,
	parent string,
) error {
	folder, err := p.find(space, key)
	if err != nil {
		return fmt.Errorf("folder: move %s: %w", key, err)
	}
	folder.Spec.Parent = &parent
	return p.write(folder)
}

func (p *Port) find(
	space string,
	key string,
) (
	folder Folder,
	err error,
) {
	listed, err := p.List(space)
	if err != nil {
		return Folder{}, err
	}
	index := slices.IndexFunc(listed, func(candidate Folder) bool {
		return candidate.Spec.Key == key
	})
	if index < 0 {
		return Folder{}, guest.Error{Kind: guest.KindNotFound, Message: missingFolder + key}
	}
	return listed[index], nil
}

func (p *Port) write(folder Folder) error {
	if _, err := p.Upsert(folder.Spec, &folder.Rev); err != nil {
		return fmt.Errorf("folder: write %s: %w", folder.Spec.Key, err)
	}
	return nil
}

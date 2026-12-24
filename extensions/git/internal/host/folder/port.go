package folder

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

const (
	missingFolder     = "no folder with key "
	maxReviseAttempts = 8
)

type port struct {
	imports  Imports
	observer Observer
}

func NewReader(imports Imports) Reader {
	return &port{imports: imports}
}

func New(
	imports Imports,
	observer Observer,
) (
	reader Reader,
	writer Writer,
	reviser Reviser,
) {
	backing := &port{imports: imports, observer: observer}
	return backing, backing, backing
}

func (p *port) List(space string) (
	folders []spec.Folder,
	err error,
) {
	result := p.imports.List(space)
	if failure := result.Err(); failure != nil {
		return nil, host.Error(p.imports.Release, *failure)
	}
	return codec.DecodeFolders(p.imports.Release, *result.OK()), nil
}

func (p *port) Upsert(
	specValue spec.Spec,
	expectedRev *uint64,
) (
	folder spec.Folder,
	err error,
) {
	result := p.imports.Upsert(codec.EncodeSpec(specValue), host.Some(expectedRev))
	if failure := result.Err(); failure != nil {
		return spec.Folder{}, host.Error(p.imports.Release, *failure)
	}
	folder = codec.DecodeFolder(p.imports.Release, *result.OK())
	p.observer.Written(folder)
	return folder, nil
}

func (p *port) Remove(
	space string,
	key string,
) error {
	return host.Unit(p.imports.Release, p.imports.Remove(space, types.FolderKey(key)))
}

func (p *port) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	result := p.imports.AllocatePath(space, hint)
	if failure := result.Err(); failure != nil {
		return "", host.Error(p.imports.Release, *failure)
	}
	return handover.Text(p.imports.Release, *result.OK()), nil
}

func (p *port) PutIcon(image []byte) (
	reference string,
	err error,
) {
	result := p.imports.PutIcon(cm.ToList(image))
	if failure := result.Err(); failure != nil {
		return "", host.Error(p.imports.Release, *failure)
	}
	return handover.Text(p.imports.Release, *result.OK()), nil
}

func (p *port) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	return host.Unit(p.imports.Release, p.imports.SetIgnorePatterns(space, types.FolderKey(key), cm.ToList(patterns)))
}

func (p *port) SetState(
	space string,
	key string,
	state spec.State,
) error {
	change := func(next *spec.Spec) { next.State = state }
	if err := p.revise(space, key, change); err != nil {
		return fmt.Errorf("folder: set state of %s: %w", key, err)
	}
	return nil
}

func (p *port) Move(
	space string,
	key string,
	parent string,
) error {
	change := func(next *spec.Spec) { next.Parent = parentOf(parent) }
	if err := p.revise(space, key, change); err != nil {
		return fmt.Errorf("folder: move %s: %w", key, err)
	}
	return nil
}

func (p *port) Relabel(
	space string,
	key string,
	label string,
) error {
	change := func(next *spec.Spec) { next.Style.Label = label }
	if err := p.revise(space, key, change); err != nil {
		return fmt.Errorf("folder: relabel %s: %w", key, err)
	}
	return nil
}

func parentOf(parent string) *string {
	if parent == "" {
		return nil
	}
	return &parent
}

func (p *port) revise(
	space string,
	key string,
	change func(*spec.Spec),
) (err error) {
	for range maxReviseAttempts {
		err = p.reviseOnce(space, key, change)
		if err == nil || problem.AsError(err).Kind != problem.KindConflict {
			return err
		}
	}
	return err
}

func (p *port) reviseOnce(
	space string,
	key string,
	change func(*spec.Spec),
) error {
	folder, err := p.find(space, key)
	if err != nil {
		return err
	}
	change(&folder.Spec)
	return p.write(folder)
}

func (p *port) find(
	space string,
	key string,
) (
	folder spec.Folder,
	err error,
) {
	listed, err := p.List(space)
	if err != nil {
		return spec.Folder{}, err
	}
	index := slices.IndexFunc(listed, func(candidate spec.Folder) bool {
		return candidate.Spec.Key == key
	})
	if index < 0 {
		return spec.Folder{}, problem.Error{Kind: problem.KindNotFound, Message: missingFolder + key}
	}
	return listed[index], nil
}

func (p *port) write(folder spec.Folder) error {
	if _, err := p.Upsert(folder.Spec, &folder.Rev); err != nil {
		return fmt.Errorf("folder: write %s: %w", folder.Spec.Key, err)
	}
	return nil
}

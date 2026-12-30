package read

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/asset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/set"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const drawingSuffix = ".svg"

func (r *manifestLoader) assets(
	id extension.ID,
	declared *set.Contributions,
) error {
	if err := r.instructions(id, declared); err != nil {
		return err
	}
	for _, icon := range icons(declared) {
		if err := r.draw(id, icon); err != nil {
			return err
		}
	}
	return nil
}

func (r *manifestLoader) instructions(
	id extension.ID,
	declared *set.Contributions,
) error {
	for index, flow := range declared.Flows {
		data, err := r.packages.File(id, flow.Instructions)
		if err != nil {
			return err
		}
		if err = asset.Instructions(data); err != nil {
			key := manifest.FlowKey(index, "instructions")
			return manifest.BadPackage{Key: key, Reason: err.Error()}
		}
	}
	return nil
}

func (r *manifestLoader) draw(
	id extension.ID,
	icon *string,
) error {
	if !strings.HasSuffix(*icon, drawingSuffix) {
		return nil
	}
	data, err := r.packages.File(id, *icon)
	if err != nil {
		return err
	}
	if err = asset.Drawing(data); err != nil {
		return manifest.BadPackage{Key: *icon, Reason: err.Error()}
	}
	*icon = string(data)
	return nil
}

func icons(
	declared *set.Contributions,
) (
	named []*string,
) {
	for index := range declared.Actions {
		named = append(named, &declared.Actions[index].Icon)
	}
	for index := range declared.Commands {
		named = append(named, &declared.Commands[index].Icon)
	}
	for index := range declared.IDETabs {
		named = append(named, &declared.IDETabs[index].Icon)
	}
	for index := range declared.Sidebars {
		named = append(named, &declared.Sidebars[index].Icon)
	}
	for _, flow := range declared.Flows {
		if flow.Badge != nil {
			named = append(named, &flow.Badge.Icon)
		}
	}
	return named
}

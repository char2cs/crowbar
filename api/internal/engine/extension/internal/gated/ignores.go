package gated

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/gate"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

type ignores struct {
	gate   gate.Gate
	setter folder.IgnoreSetter
}

func NewIgnores(
	through gate.Gate,
	setter folder.IgnoreSetter,
) folder.IgnoreSetter {
	return &ignores{gate: through, setter: setter}
}

func (i *ignores) SetIgnorePatterns(
	ctx context.Context,
	owner extension.ID,
	spaceID string,
	key model.FolderKey,
	patterns []string,
) error {
	return i.gate.Write(owner, func() error {
		return i.setter.SetIgnorePatterns(ctx, owner, spaceID, key, patterns)
	})
}

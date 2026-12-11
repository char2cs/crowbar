package extensionlife

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type CommandFolders interface {
	DetachAllOf(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
	) (
		domainfolder.Tree,
		error,
	)
	DeleteEmptyOf(
		ctx context.Context,
		space string,
		owner domainfolder.Owner,
		working domainfolder.Working,
	) (
		domainfolder.Tree,
		error,
	)
}

package folder

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Place interface {
	Place(
		ctx context.Context,
		space string,
		thread thread.ID,
		at domainfolder.Placement,
		working threadview.Working,
	) error
	Drop(
		ctx context.Context,
		space string,
		thread thread.ID,
		working threadview.Working,
	) error
}

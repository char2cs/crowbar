package apply

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CommandChats interface {
	HaltOwned(
		ctx context.Context,
		owner extension.ID,
	) error
}

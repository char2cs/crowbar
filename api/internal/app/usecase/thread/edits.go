package thread

import "context"

type Edits interface {
	Rename(
		ctx context.Context,
		id string,
		title string,
		source string,
	) error
	SetPermissionLevel(
		ctx context.Context,
		id string,
		level string,
	) error
	SetSelection(
		ctx context.Context,
		id string,
		model string,
		effort string,
	) error
}

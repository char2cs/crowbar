package renamer

import (
	"context"
)

type Renamer interface {
	Rename(
		ctx context.Context,
		id string,
		title string,
		source string,
	) error
	RenameByRunner(
		ctx context.Context,
		runnerID string,
		title string,
		source string,
	) error
}

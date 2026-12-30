package engagement

import "context"

type Keeper interface {
	Keep(
		ctx context.Context,
		id string,
		dir string,
	) error
}

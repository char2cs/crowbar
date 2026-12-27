package courier

import "context"

type Carrier interface {
	Carry(
		ctx context.Context,
		errand Errand,
	)
}

package operator

import "context"

type Approver interface {
	Approve(ctx context.Context, extension string) error
}

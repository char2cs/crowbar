package bundle

import "context"

type bundledEnroller interface {
	Enroll(ctx context.Context, unpacked Unpacked) error
}

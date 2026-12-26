package permission

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/settingsview"
)

type Approvals interface {
	List(
		ctx context.Context,
	) (
		views []settingsview.GrantView,
		err error,
	)
	Approve(
		ctx context.Context,
		grantID string,
		client string,
	) error
	Revoke(
		ctx context.Context,
		grantID string,
		client string,
	) error
}

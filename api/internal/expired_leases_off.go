//go:build !testhooks

package internal

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

func bindExpiredLeases(
	_ func(count ExpiredLeases),
	_ operation.ExpiredCounter,
	_ Clock,
) {
}

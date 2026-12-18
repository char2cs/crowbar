package net

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func deadline(
	requested time.Duration,
) (
	limit time.Duration,
	err error,
) {
	if requested < 0 || requested > ceiling.MaxFetchTimeout {
		return 0, fault.Invalid{Reason: "timeout out of range"}
	}
	if requested == 0 {
		return ceiling.DefaultFetchTimeout, nil
	}
	return requested, nil
}

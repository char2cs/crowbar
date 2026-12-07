package net

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func deadline(
	requested time.Duration,
) (
	limit time.Duration,
	err error,
) {
	if requested < 0 || requested > model.MaxFetchTimeout {
		return 0, model.Invalid{Reason: "timeout out of range"}
	}
	if requested == 0 {
		return model.DefaultFetchTimeout, nil
	}
	return requested, nil
}

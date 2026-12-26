package logring

import (
	"github.com/char2cs/crowbar/api/internal/core/logring/internal/buffer"
)

func New() Ring {
	return buffer.New()
}

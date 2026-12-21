package inboundcore

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	modelcanonical "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

var (
	ErrUnsupportedFormat = errors.New("agents: unsupported hook format")

	ErrUndeclaredEvent = errors.New("agents: undeclared hook event")
)

type Core interface {
	Parse(
		canonical string,
		raw []byte,
		channel descriptor.Channel,
	) (
		modelcanonical.Event,
		error,
	)
}

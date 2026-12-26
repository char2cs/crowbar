package runner

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrUnauthorized      = fmt.Errorf("agent: token not accepted: %w", problem.ErrUnauthorized)
	ErrServerNotInjected = fmt.Errorf("agent: server not injected for this token: %w", problem.ErrNotFound)
)

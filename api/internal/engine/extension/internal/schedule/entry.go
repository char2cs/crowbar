package schedule

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Entry struct {
	ID    string
	Every time.Duration
}

type dueKey struct {
	extension domain.ExtensionID
	entry     string
	space     string
}

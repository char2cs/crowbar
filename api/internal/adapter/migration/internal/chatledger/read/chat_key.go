package read

import (
	"time"
)

type chatKey struct {
	oldest  time.Time
	undated bool
}

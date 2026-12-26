package doc

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
)

type Reader interface {
	subscription.Gate
	topic.Source
}

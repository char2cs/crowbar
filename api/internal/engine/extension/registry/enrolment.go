package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type enrolment struct {
	member   bundle.Entry
	offer    Offer
	ask      Ask
	storage  int
	release  record.Release
	decision grant.Decision
}

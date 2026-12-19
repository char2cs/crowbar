package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func OfferName(offer any) string {
	return spec.OfferName(offer)
}

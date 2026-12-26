package fact

import (
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Spec struct {
	ID      string
	Kind    domainoperation.Kind
	Label   string
	Subject Subject
	Origin  event.Origin
	Items   []domainoperation.Item
	Intent  *Intent
}

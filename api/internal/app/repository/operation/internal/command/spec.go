package command

import (
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
)

type Spec struct {
	ID      string
	Kind    domainoperation.Kind
	Label   string
	Subject Subject
	Origin  origin.Origin
	Items   []domainoperation.Item
	Intent  *Intent
}

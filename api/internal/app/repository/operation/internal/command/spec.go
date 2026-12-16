package command

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Spec struct {
	ID      string
	Kind    domainoperation.Kind
	Label   string
	Subject Subject
	Origin  domain.Origin
	Items   []domainoperation.Item
	Intent  *Intent
}

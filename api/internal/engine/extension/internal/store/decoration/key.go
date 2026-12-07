package decoration

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const keySeparator = "/"

type Key struct {
	Owner   domain.ExtensionID `json:"owner"`
	Space   string             `json:"space"`
	Target  Target             `json:"target"`
	Surface string             `json:"surface"`
}

func (k Key) String() string {
	return strings.Join(
		[]string{
			k.Owner.String(),
			k.Space,
			string(k.Target.Kind),
			k.Target.ID,
			k.Surface,
		},
		keySeparator,
	)
}

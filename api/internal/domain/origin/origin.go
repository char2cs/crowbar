package origin

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	OriginKindUser  = "user"
	OriginKindAgent = "agent"
	OriginKindEvent = "event"
	OriginKindPage  = "page"
)

type Origin struct {
	kind string
	name string
}

func UserOrigin() Origin {
	return Origin{kind: OriginKindUser}
}

func NewOrigin(
	kind string,
	name string,
) (
	Origin,
	error,
) {
	switch kind {
	case OriginKindUser:
		return checkedUserOrigin(name)
	case OriginKindAgent, OriginKindEvent, OriginKindPage:
		return namedOrigin(kind, name)
	default:
		return Origin{}, problem.New(
			problem.InvalidArgument,
			fmt.Sprintf("origin kind %q is not user, agent, event or page", kind),
		)
	}
}

func checkedUserOrigin(
	name string,
) (
	Origin,
	error,
) {
	if name != "" {
		return Origin{}, problem.New(problem.InvalidArgument, "origin user takes no name")
	}
	return UserOrigin(), nil
}

func namedOrigin(
	kind string,
	name string,
) (
	Origin,
	error,
) {
	if name == "" {
		return Origin{}, problem.New(problem.InvalidArgument, fmt.Sprintf("origin %s needs a name", kind))
	}
	return Origin{kind: kind, name: name}, nil
}

func (o Origin) Kind() string { return o.kind }

func (o Origin) Name() string { return o.name }

func (o Origin) IsUser() bool { return o.kind == OriginKindUser }

func (o Origin) Equal(other Origin) bool { return o == other }

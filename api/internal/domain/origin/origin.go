package origin

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	KindUser  = "user"
	KindAgent = "agent"
	KindEvent = "event"
	KindPage  = "page"
)

type Origin struct {
	kind string
	name string
}

func User() Origin {
	return Origin{kind: KindUser}
}

func New(
	kind string,
	name string,
) (
	Origin,
	error,
) {
	switch kind {
	case KindUser:
		return userOrigin(name)
	case KindAgent, KindEvent, KindPage:
		return namedOrigin(kind, name)
	default:
		return Origin{}, problem.New(
			problem.InvalidArgument,
			fmt.Sprintf("origin kind %q is not user, agent, event or page", kind),
		)
	}
}

func userOrigin(
	name string,
) (
	Origin,
	error,
) {
	if name != "" {
		return Origin{}, problem.New(problem.InvalidArgument, "origin user takes no name")
	}
	return User(), nil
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

func (o Origin) IsUser() bool { return o.kind == KindUser }

func (o Origin) Equal(other Origin) bool { return o == other }

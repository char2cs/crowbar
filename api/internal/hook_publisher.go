package internal

import (
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
)

type hookPublisher struct {
	home string
}

func (p hookPublisher) Publish(
	url string,
) error {
	return hookurl.Publish(p.home, url)
}

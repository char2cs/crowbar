package view

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Wiring interface {
	Host() *fake.Host
	Service() lock.Service
}

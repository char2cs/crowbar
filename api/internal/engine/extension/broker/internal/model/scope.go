package model

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Scope struct {
	Space     string
	Allocated []string
}

type StopScope struct {
	Owner    domain.ExtensionID
	Template string
}

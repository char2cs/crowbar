package system

import "github.com/google/uuid"

type Identifiers struct {
	mint func() string
}

func NewIdentifiers() Identifiers {
	return Identifiers{mint: uuid.NewString}
}

func (g Identifiers) New() string {
	return g.mint()
}

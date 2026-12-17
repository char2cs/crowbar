package internal

import "github.com/google/uuid"

type idGenerator struct {
	mint func() string
}

func newIDGenerator() idGenerator {
	return idGenerator{mint: uuid.NewString}
}

func (g idGenerator) New() string {
	return g.mint()
}

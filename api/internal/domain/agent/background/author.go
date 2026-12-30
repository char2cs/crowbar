package background

import "cmp"

type Author string

const (
	AuthorPerson    Author = "person"
	AuthorAgent     Author = "agent"
	AuthorExtension Author = "extension"
)

func (a Author) OrPerson() Author {
	return cmp.Or(a, AuthorPerson)
}

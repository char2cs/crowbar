package review

import "strings"

const shortsPerID = 4

type minter struct {
	names Names
}

func (m minter) Mint() string {
	var id strings.Builder
	for range shortsPerID {
		id.WriteString(m.names.Short())
	}
	return id.String()
}

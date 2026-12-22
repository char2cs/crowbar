package subscription

import (
	"fmt"
	"strings"
)

const kindSeparator = ":"

type Scope struct {
	Kind Kind
	Key  string
}

func Parse(
	raw string,
) (
	scope Scope,
	err error,
) {
	if Kind(raw).unkeyed() {
		return Scope{Kind: Kind(raw)}, nil
	}
	kind, key, _ := strings.Cut(raw, kindSeparator)
	if !Kind(kind).keyed() {
		return Scope{}, fmt.Errorf("%w kind %q", ErrUnknown, kind)
	}
	if key == "" {
		return Scope{}, fmt.Errorf("%w: %q", ErrNoKey, raw)
	}
	return Scope{Kind: Kind(kind), Key: key}, nil
}

func (s Scope) String() (name string) {
	if s.Key == "" {
		return string(s.Kind)
	}
	return string(s.Kind) + kindSeparator + s.Key
}

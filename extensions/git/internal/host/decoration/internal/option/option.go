package option

import (
	"go.bytecodealliance.org/cm"
)

func Of(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func TextOf(value string) cm.Option[string] {
	if value == "" {
		return cm.None[string]()
	}
	return cm.Some(value)
}

package decoration

import "go.bytecodealliance.org/cm"

func optionOf(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func textOf(value string) cm.Option[string] {
	if value == "" {
		return cm.None[string]()
	}
	return cm.Some(value)
}

func stringOf(option cm.Option[string]) string {
	if value := option.Some(); value != nil {
		return *value
	}
	return ""
}

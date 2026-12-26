package codec

import (
	"encoding"
	"reflect"
)

func hasJSONMethods(t reflect.Type) bool {
	if t.PkgPath() == "" || isJSONTime(t) {
		return false
	}
	switch reflect.New(t).Interface().(type) {
	case jsonMarshaler, jsonUnmarshaler, encoding.TextMarshaler, encoding.TextUnmarshaler:
		return true
	}
	return false
}

package guest

import (
	"encoding"
	"encoding/json"
	"reflect"
)

func hasJSONMethods(t reflect.Type) bool {
	if t.PkgPath() == "" || isJSONTime(t) {
		return false
	}
	switch reflect.New(t).Interface().(type) {
	case json.Marshaler, json.Unmarshaler, encoding.TextMarshaler, encoding.TextUnmarshaler:
		return true
	}
	return false
}

package codec

import (
	"reflect"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/tag"
)

type jsonTypes struct {
	fields  map[reflect.Type][]tag.JsonField
	methods map[reflect.Type]bool
}

func newJSONTypes() *jsonTypes {
	return &jsonTypes{fields: map[reflect.Type][]tag.JsonField{}, methods: map[reflect.Type]bool{}}
}

func (t *jsonTypes) fieldsOf(of reflect.Type) (
	fields []tag.JsonField,
	err error,
) {
	if fields, found := t.fields[of]; found {
		return fields, nil
	}
	if fields, err = tag.JsonFields(of); err != nil {
		return nil, err
	}
	t.fields[of] = fields
	return fields, nil
}

func (t *jsonTypes) hasMethods(of reflect.Type) (has bool) {
	has, found := t.methods[of]
	if !found {
		has = hasJSONMethods(of)
		t.methods[of] = has
	}
	return has
}

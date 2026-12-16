package guest

import (
	"reflect"
	"slices"
	"strings"
)

const (
	jsonTagKey      = "json"
	jsonTagSkip     = "-"
	jsonTagOmit     = "omitempty"
	jsonTagSplitter = ","
)

type jsonField struct {
	name      string
	index     []int
	omitEmpty bool
}

func jsonFields(t reflect.Type) (fields []jsonField) {
	for i := range t.NumField() {
		fields = append(fields, jsonFieldsOf(t.Field(i), i)...)
	}
	return fields
}

func jsonFieldsOf(
	field reflect.StructField,
	position int,
) []jsonField {
	tag := field.Tag.Get(jsonTagKey)
	if tag == jsonTagSkip {
		return nil
	}
	name, options, _ := strings.Cut(tag, jsonTagSplitter)
	embedded := field.Anonymous && name == "" && field.Type.Kind() == reflect.Struct
	if embedded {
		return jsonEmbedded(field.Type, position)
	}
	if !field.IsExported() {
		return nil
	}
	if name == "" {
		name = field.Name
	}
	omit := slices.Contains(strings.Split(options, jsonTagSplitter), jsonTagOmit)
	return []jsonField{{name: name, index: []int{position}, omitEmpty: omit}}
}

func jsonEmbedded(
	t reflect.Type,
	position int,
) []jsonField {
	inner := jsonFields(t)
	for i := range inner {
		inner[i].index = append([]int{position}, inner[i].index...)
	}
	return inner
}

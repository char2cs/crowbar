package guest

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

const (
	jsonTagKey      = "json"
	jsonTagSkip     = "-"
	jsonTagOmit     = "omitempty"
	jsonTagString   = "string"
	jsonTagSplitter = ","
)

type jsonField struct {
	name      string
	index     []int
	omitEmpty bool
}

func jsonFields(t reflect.Type) (
	fields []jsonField,
	err error,
) {
	if fields, err = collectJSONFields(t); err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(fields))
	for _, field := range fields {
		if seen[field.name] {
			return nil, fmt.Errorf("%w: %s declares field %q twice", ErrJSON, t, field.name)
		}
		seen[field.name] = true
	}
	return fields, nil
}

func collectJSONFields(t reflect.Type) (
	fields []jsonField,
	err error,
) {
	for i := range t.NumField() {
		found, err := jsonFieldsOf(t.Field(i), i)
		if err != nil {
			return nil, err
		}
		fields = append(fields, found...)
	}
	return fields, nil
}

func jsonFieldsOf(
	field reflect.StructField,
	position int,
) (
	fields []jsonField,
	err error,
) {
	tag := field.Tag.Get(jsonTagKey)
	if tag == jsonTagSkip {
		return nil, nil
	}
	name, options, _ := strings.Cut(tag, jsonTagSplitter)
	choices := strings.Split(options, jsonTagSplitter)
	embedded := field.Anonymous && name == ""
	if slices.Contains(choices, jsonTagString) {
		return nil, fmt.Errorf("%w: field %s uses the string option", ErrJSON, field.Name)
	}
	if embedded && isJSONStructPointer(field.Type) {
		return nil, fmt.Errorf("%w: field %s embeds a pointer", ErrJSON, field.Name)
	}
	if embedded && field.Type.Kind() == reflect.Struct {
		return jsonEmbedded(field.Type, position)
	}
	if !field.IsExported() {
		return nil, nil
	}
	if name == "" {
		name = field.Name
	}
	return []jsonField{{name: name, index: []int{position}, omitEmpty: slices.Contains(choices, jsonTagOmit)}}, nil
}

func isJSONStructPointer(t reflect.Type) bool {
	return t.Kind() == reflect.Pointer && t.Elem().Kind() == reflect.Struct
}

func jsonEmbedded(
	t reflect.Type,
	position int,
) (
	fields []jsonField,
	err error,
) {
	if fields, err = collectJSONFields(t); err != nil {
		return nil, err
	}
	for i := range fields {
		fields[i].index = append([]int{position}, fields[i].index...)
	}
	return fields, nil
}

package codec

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/tag"
)

const (
	jsonDecimalBase = 10
	jsonBitsInt     = 64
)

func DecodeJSON(
	data []byte,
	target any,
) error {
	destination := reflect.ValueOf(target)
	if destination.Kind() != reflect.Pointer || destination.IsNil() {
		return fmt.Errorf("decode json: %w: target is not a non-nil pointer", tag.ErrJSON)
	}
	tree, err := parseJSON(data)
	if err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	if err = assignJSON(destination.Elem(), tree); err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	return nil
}

func parseJSON(data []byte) (
	tree any,
	err error,
) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err = decoder.Decode(&tree); err != nil {
		return nil, fmt.Errorf("%w: %w", tag.ErrJSON, err)
	}
	var trailing any
	if err = decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: data after the top-level value", tag.ErrJSON)
	}
	return tree, nil
}

func assignJSON(
	destination reflect.Value,
	tree any,
) error {
	if hasJSONMethods(destination.Type()) {
		return fmt.Errorf("%w: %s has custom JSON methods", tag.ErrJSON, destination.Type())
	}
	if tree == nil {
		return assignJSONNull(destination)
	}
	kind := destination.Kind()
	switch {
	case kind == reflect.Pointer:
		return assignJSONPointer(destination, tree)
	case kind == reflect.Interface:
		return assignJSONInterface(destination, tree)
	case kind == reflect.Bool || kind == reflect.String:
		return assignJSONScalar(destination, tree)
	case isJSONSigned(kind) || isJSONUnsigned(kind) || isJSONFloat(kind):
		return assignJSONNumber(destination, tree)
	case kind == reflect.Slice || kind == reflect.Array:
		return assignJSONList(destination, tree)
	case kind == reflect.Map:
		return assignJSONMap(destination, tree)
	case kind == reflect.Struct:
		return assignJSONStruct(destination, tree)
	}
	return jsonMismatch(destination, tree)
}

func jsonMismatch(
	destination reflect.Value,
	tree any,
) error {
	return fmt.Errorf("%w: cannot decode %T into %s", tag.ErrJSON, tree, destination.Type())
}

func assignJSONNull(destination reflect.Value) error {
	kind := destination.Kind()
	nilable := kind == reflect.Pointer || kind == reflect.Interface || kind == reflect.Map || kind == reflect.Slice
	if nilable {
		destination.SetZero()
	}
	return nil
}

func assignJSONPointer(
	destination reflect.Value,
	tree any,
) error {
	if destination.IsNil() {
		destination.Set(reflect.New(destination.Type().Elem()))
	}
	return assignJSON(destination.Elem(), tree)
}

func assignJSONInterface(
	destination reflect.Value,
	tree any,
) error {
	if destination.NumMethod() != 0 {
		return jsonMismatch(destination, tree)
	}
	plain, err := plainJSON(tree)
	if err != nil {
		return err
	}
	destination.Set(reflect.ValueOf(plain))
	return nil
}

func plainJSON(tree any) (
	plain any,
	err error,
) {
	switch node := tree.(type) {
	case json.Number:
		return node.Float64()
	case []any:
		return plainJSONList(node)
	case map[string]any:
		return plainJSONMembers(node)
	}
	return tree, nil
}

func plainJSONList(node []any) (
	items []any,
	err error,
) {
	items = make([]any, len(node))
	for i, item := range node {
		if items[i], err = plainJSON(item); err != nil {
			return nil, err
		}
	}
	return items, nil
}

func plainJSONMembers(node map[string]any) (
	members map[string]any,
	err error,
) {
	members = make(map[string]any, len(node))
	for key, item := range node {
		if members[key], err = plainJSON(item); err != nil {
			return nil, err
		}
	}
	return members, nil
}

func assignJSONScalar(
	destination reflect.Value,
	tree any,
) error {
	switch value := tree.(type) {
	case bool:
		if destination.Kind() == reflect.Bool {
			destination.SetBool(value)
			return nil
		}
	case string:
		if destination.Kind() == reflect.String {
			destination.SetString(value)
			return nil
		}
	}
	return jsonMismatch(destination, tree)
}

func assignJSONNumber(
	destination reflect.Value,
	tree any,
) error {
	number, ok := tree.(json.Number)
	if !ok {
		return jsonMismatch(destination, tree)
	}
	text := number.String()
	kind := destination.Kind()
	if isJSONFloat(kind) {
		return assignJSONFloat(destination, text, tree)
	}
	if isJSONUnsigned(kind) {
		return assignJSONUint(destination, text, tree)
	}
	return assignJSONInt(destination, text, tree)
}

func assignJSONInt(
	destination reflect.Value,
	text string,
	tree any,
) error {
	value, err := strconv.ParseInt(text, jsonDecimalBase, jsonBitsInt)
	if err != nil || destination.OverflowInt(value) {
		return jsonMismatch(destination, tree)
	}
	destination.SetInt(value)
	return nil
}

func assignJSONUint(
	destination reflect.Value,
	text string,
	tree any,
) error {
	value, err := strconv.ParseUint(text, jsonDecimalBase, jsonBitsInt)
	if err != nil || destination.OverflowUint(value) {
		return jsonMismatch(destination, tree)
	}
	destination.SetUint(value)
	return nil
}

func assignJSONFloat(
	destination reflect.Value,
	text string,
	tree any,
) error {
	value, err := strconv.ParseFloat(text, jsonBitsInt)
	if err != nil || destination.OverflowFloat(value) {
		return jsonMismatch(destination, tree)
	}
	destination.SetFloat(value)
	return nil
}

func assignJSONList(
	destination reflect.Value,
	tree any,
) error {
	if text, isText := tree.(string); isText && isJSONBytes(destination) {
		return assignJSONBytes(destination, text, tree)
	}
	items, ok := tree.([]any)
	if !ok {
		return jsonMismatch(destination, tree)
	}
	if destination.Kind() == reflect.Slice {
		destination.Set(reflect.MakeSlice(destination.Type(), len(items), len(items)))
	}
	if len(items) > destination.Len() {
		return jsonMismatch(destination, tree)
	}
	for i, item := range items {
		if err := assignJSON(destination.Index(i), item); err != nil {
			return err
		}
	}
	return nil
}

func isJSONBytes(destination reflect.Value) bool {
	return destination.Kind() == reflect.Slice && destination.Type().Elem().Kind() == reflect.Uint8
}

func assignJSONBytes(
	destination reflect.Value,
	text string,
	tree any,
) error {
	data, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return jsonMismatch(destination, tree)
	}
	destination.SetBytes(data)
	return nil
}

func assignJSONMap(
	destination reflect.Value,
	tree any,
) error {
	members, ok := tree.(map[string]any)
	if !ok || destination.Type().Key().Kind() != reflect.String {
		return jsonMismatch(destination, tree)
	}
	if destination.IsNil() {
		destination.Set(reflect.MakeMapWithSize(destination.Type(), len(members)))
	}
	for key, item := range members {
		element := reflect.New(destination.Type().Elem()).Elem()
		if err := assignJSON(element, item); err != nil {
			return err
		}
		destination.SetMapIndex(jsonKey(destination.Type().Key(), key), element)
	}
	return nil
}

func assignJSONStruct(
	destination reflect.Value,
	tree any,
) error {
	if isJSONTime(destination.Type()) {
		return assignJSONTime(destination, tree)
	}
	members, ok := tree.(map[string]any)
	if !ok {
		return jsonMismatch(destination, tree)
	}
	fields, err := tag.JsonFields(destination.Type())
	if err != nil {
		return err
	}
	for key, item := range members {
		field, found := findJSONField(fields, key)
		if !found {
			continue
		}
		if err := assignJSON(destination.FieldByIndex(field.Index), item); err != nil {
			return err
		}
	}
	return nil
}

func findJSONField(
	fields []tag.JsonField,
	key string,
) (
	tag.JsonField,
	bool,
) {
	for _, field := range fields {
		if field.Name == key {
			return field, true
		}
	}
	for _, field := range fields {
		if strings.EqualFold(field.Name, key) {
			return field, true
		}
	}
	return tag.JsonField{}, false
}

func assignJSONTime(
	destination reflect.Value,
	tree any,
) error {
	text, ok := tree.(string)
	if !ok {
		return jsonMismatch(destination, tree)
	}
	moment, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return fmt.Errorf("%w: %w", tag.ErrJSON, err)
	}
	destination.Set(reflect.ValueOf(moment))
	return nil
}

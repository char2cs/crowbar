package codec

import (
	"encoding/base64"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/tag"
)

const (
	jsonNull        = "null"
	jsonHex         = "0123456789abcdef"
	jsonReplacement = `\ufffd`
	jsonFloatSmall  = 1e-6
	jsonFloatLarge  = 1e21
	jsonFloat32Bits = 32
	jsonFloat64Bits = 64
	jsonDecimal     = 10
	jsonLineSep     = '\u2028'
	jsonParaSep     = '\u2029'
	jsonFirstPrint  = 0x20
	jsonNibble      = 0xf
	jsonNibbleBits  = 4
	jsonTopShift    = 12
	jsonQuotes      = `""`
	jsonLongestRune = 6
	jsonGrowth      = 2
	jsonFollows     = 256
)

func isJSONTime(t reflect.Type) bool {
	return t == reflect.TypeFor[time.Time]()
}

func EncodeJSON(value any) (
	encoded []byte,
	err error,
) {
	encoded, err = newJSONTypes().append(nil, reflect.ValueOf(value))
	if err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}
	return encoded, nil
}

func EncodeJSONText(value any) (
	text string,
	err error,
) {
	encoded, err := EncodeJSON(value)
	if err != nil {
		return "", err
	}
	return unsafe.String(unsafe.SliceData(encoded), len(encoded)), nil
}

func (t *jsonTypes) append(
	out []byte,
	v reflect.Value,
) (
	[]byte,
	error,
) {
	if !v.IsValid() {
		return append(out, jsonNull...), nil
	}
	if t.hasMethods(v.Type()) {
		return nil, fmt.Errorf("%w: %s has custom JSON methods", tag.ErrJSON, v.Type())
	}
	kind := v.Kind()
	switch {
	case kind == reflect.Bool:
		return strconv.AppendBool(out, v.Bool()), nil
	case isJSONSigned(kind):
		return strconv.AppendInt(out, v.Int(), jsonDecimal), nil
	case isJSONUnsigned(kind):
		return strconv.AppendUint(out, v.Uint(), jsonDecimal), nil
	case isJSONFloat(kind):
		return appendJSONFloat(out, v)
	case kind == reflect.String:
		return appendJSONString(out, v.String()), nil
	case kind == reflect.Pointer || kind == reflect.Interface:
		return t.appendIndirect(out, v)
	case kind == reflect.Slice || kind == reflect.Array:
		return t.appendList(out, v)
	case kind == reflect.Map:
		return t.appendMap(out, v)
	case kind == reflect.Struct:
		return t.appendStruct(out, v)
	}
	return nil, fmt.Errorf("%w: cannot encode %s", tag.ErrJSON, v.Type())
}

func isJSONSigned(kind reflect.Kind) bool {
	return kind >= reflect.Int && kind <= reflect.Int64
}

func isJSONUnsigned(kind reflect.Kind) bool {
	return kind >= reflect.Uint && kind <= reflect.Uintptr
}

func isJSONFloat(kind reflect.Kind) bool {
	return kind == reflect.Float32 || kind == reflect.Float64
}

func appendJSONFloat(
	out []byte,
	v reflect.Value,
) (
	[]byte,
	error,
) {
	number := v.Float()
	if math.IsInf(number, 0) || math.IsNaN(number) {
		return nil, fmt.Errorf("%w: cannot encode %v", tag.ErrJSON, number)
	}
	bits := jsonFloat64Bits
	if v.Kind() == reflect.Float32 {
		bits = jsonFloat32Bits
	}
	magnitude := math.Abs(number)
	exponential := magnitude != 0 && (magnitude < jsonFloatSmall || magnitude >= jsonFloatLarge)
	if exponential {
		return strconv.AppendFloat(out, number, 'e', -1, bits), nil
	}
	return strconv.AppendFloat(out, number, 'f', -1, bits), nil
}

func (t *jsonTypes) appendIndirect(
	out []byte,
	v reflect.Value,
) (
	[]byte,
	error,
) {
	if v.IsNil() {
		return append(out, jsonNull...), nil
	}
	return t.append(out, v.Elem())
}

func (t *jsonTypes) appendList(
	out []byte,
	v reflect.Value,
) (
	[]byte,
	error,
) {
	if v.Kind() == reflect.Slice && v.IsNil() {
		return append(out, jsonNull...), nil
	}
	if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
		return appendJSONBytes(out, v.Bytes()), nil
	}
	out = append(out, '[')
	for i := range v.Len() {
		var err error
		out = appendJSONSeparator(out, i)
		if out, err = t.append(out, v.Index(i)); err != nil {
			return nil, err
		}
	}
	return append(out, ']'), nil
}

func appendJSONBytes(
	out []byte,
	data []byte,
) []byte {
	out = append(out, '"')
	out = base64.StdEncoding.AppendEncode(out, data)
	return append(out, '"')
}

func appendJSONSeparator(
	out []byte,
	written int,
) []byte {
	if written == 0 {
		return out
	}
	return append(out, ',')
}

func (t *jsonTypes) appendMap(
	out []byte,
	v reflect.Value,
) (
	[]byte,
	error,
) {
	if v.IsNil() {
		return append(out, jsonNull...), nil
	}
	if v.Type().Key().Kind() != reflect.String {
		return nil, fmt.Errorf("%w: cannot encode %s", tag.ErrJSON, v.Type())
	}
	keys := make([]string, 0, v.Len())
	for iter := v.MapRange(); iter.Next(); {
		keys = append(keys, iter.Key().String())
	}
	slices.Sort(keys)
	out = append(out, '{')
	for i, key := range keys {
		var err error
		out = appendJSONSeparator(out, i)
		out = appendJSONString(out, key)
		out = append(out, ':')
		if out, err = t.append(out, v.MapIndex(jsonKey(v.Type().Key(), key))); err != nil {
			return nil, err
		}
	}
	return append(out, '}'), nil
}

func jsonKey(
	keyType reflect.Type,
	key string,
) reflect.Value {
	value := reflect.New(keyType).Elem()
	value.SetString(key)
	return value
}

func (t *jsonTypes) appendStruct(
	out []byte,
	v reflect.Value,
) (
	[]byte,
	error,
) {
	if isJSONTime(v.Type()) {
		return appendJSONString(out, v.Interface().(time.Time).Format(time.RFC3339Nano)), nil
	}
	out = append(out, '{')
	written := 0
	fields, err := t.fieldsOf(v.Type())
	if err != nil {
		return nil, err
	}
	for _, field := range fields {
		member := v.FieldByIndex(field.Index)
		if field.OmitEmpty && member.IsZero() {
			continue
		}
		out = appendJSONSeparator(out, written)
		out = appendJSONString(out, field.Name)
		out = append(out, ':')
		if out, err = t.append(out, member); err != nil {
			return nil, err
		}
		written++
	}
	return append(out, '}'), nil
}

func appendJSONString(
	out []byte,
	text string,
) []byte {
	out = append(roomFor(out, jsonStringSize(text)), '"')
	for _, r := range text {
		out = appendJSONRune(out, r)
	}
	return append(out, '"')
}

func roomFor(
	out []byte,
	size int,
) (grown []byte) {
	if cap(out)-len(out) >= size {
		return out
	}
	grown = make([]byte, len(out), max(len(out)+size+jsonFollows, jsonGrowth*cap(out)))
	copy(grown, out)
	return grown
}

func jsonStringSize(text string) (size int) {
	var escaped [jsonLongestRune]byte
	size = len(jsonQuotes)
	for _, r := range text {
		size += len(appendJSONRune(escaped[:0], r))
	}
	return size
}

func appendJSONRune(
	out []byte,
	r rune,
) []byte {
	switch r {
	case utf8.RuneError:
		return append(out, jsonReplacement...)
	case '"', '\\':
		return append(out, '\\', byte(r))
	case '\n':
		return append(out, '\\', 'n')
	case '\r':
		return append(out, '\\', 'r')
	case '\t':
		return append(out, '\\', 't')
	case '<', '>', '&', jsonLineSep, jsonParaSep:
		return appendJSONEscape(out, r)
	}
	if r < jsonFirstPrint {
		return appendJSONEscape(out, r)
	}
	return utf8.AppendRune(out, r)
}

func appendJSONEscape(
	out []byte,
	r rune,
) []byte {
	out = append(out, '\\', 'u')
	for shift := jsonTopShift; shift >= 0; shift -= jsonNibbleBits {
		out = append(out, jsonHex[(r>>shift)&jsonNibble])
	}
	return out
}

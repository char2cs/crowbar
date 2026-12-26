package payload

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mapwalk"
)

type Payload[E any] struct {
	Canonical string
	Fields    map[string]E
	Decoded   map[string]any
	Resolve   Resolver[E]
}

func (p Payload[E]) Over(
	doc map[string]any,
) Payload[E] {
	p.Decoded = doc
	return p
}

func (p Payload[E]) Get(
	name string,
) string {
	return p.String(p.Fields[name])
}

func (p Payload[E]) Present(
	expr E,
) bool {
	_, found := p.Resolve(p.Decoded, expr)
	return found
}

func (p Payload[E]) IsNull(
	expr E,
) bool {
	value, found := p.Resolve(p.Decoded, expr)
	return found && value == nil
}

func (p Payload[E]) String(
	expr E,
) string {
	value, _ := p.Resolve(p.Decoded, expr)
	text, _ := value.(string)
	return text
}

func (p Payload[E]) Bool(
	expr E,
) (
	bool,
	bool,
) {
	value, _ := p.Resolve(p.Decoded, expr)
	flag, isBool := value.(bool)
	return flag, isBool
}

func Mapped(
	table map[string]string,
	value string,
) string {
	if out, ok := table[value]; ok {
		return out
	}
	return value
}

func (p Payload[E]) Scalar(
	expr E,
) (
	string,
	bool,
) {
	value, _ := p.Resolve(p.Decoded, expr)
	return mapwalk.ScalarOf(value)
}

func (p Payload[E]) Captured(
	expr E,
) (
	text string,
	literal bool,
	ok bool,
) {
	value, _ := p.Resolve(p.Decoded, expr)
	text, ok = mapwalk.ScalarOf(value)
	return text, isLiteral(value), ok
}

func isLiteral(value any) bool {
	switch value.(type) {
	case bool, float32, float64, int, int64, json.Number:
		return true
	default:
		return false
	}
}

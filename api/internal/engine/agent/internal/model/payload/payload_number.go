package payload

import (
	"encoding/json"
	"time"
)

func (p Payload[E]) Int(
	expr E,
) (
	int,
	bool,
) {
	number, ok := p.Float(expr)
	if !ok {
		return 0, false
	}
	return int(number), true
}

func (p Payload[E]) Float(
	expr E,
) (
	float64,
	bool,
) {
	value, _ := p.Resolve(p.Decoded, expr)
	return floatOf(value)
}

func floatOf(value any) (
	float64,
	bool,
) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		number, err := typed.Float64()
		if err != nil {
			return 0, false
		}
		return number, true
	default:
		return 0, false
	}
}

func (p Payload[E]) Time(
	expr E,
) (
	time.Time,
	bool,
) {
	if seconds, ok := p.Float(expr); ok {
		return time.Unix(int64(seconds), 0).UTC(), true
	}
	return parseRFC3339(p.String(expr))
}

func parseRFC3339(raw string) (
	time.Time,
	bool,
) {
	if raw == "" {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

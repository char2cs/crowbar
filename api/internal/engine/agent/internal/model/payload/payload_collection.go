package payload

import "encoding/json"

func (p Payload[E]) List(
	expr E,
) []any {
	value, _ := p.Resolve(p.Decoded, expr)
	items, _ := value.([]any)
	return items
}

func (p Payload[E]) Objects(
	expr E,
) (out []map[string]any) {
	value, _ := p.Resolve(p.Decoded, expr)
	items, isArray := value.([]any)
	if !isArray {
		return nil
	}
	out = make([]map[string]any, 0, len(items))
	for _, item := range items {
		if object, isObject := item.(map[string]any); isObject {
			out = append(out, object)
		}
	}
	return out
}

func (p Payload[E]) Strings(
	expr E,
) (out []string) {
	value, _ := p.Resolve(p.Decoded, expr)
	items, isArray := value.([]any)
	if !isArray {
		return nil
	}
	out = make([]string, 0, len(items))
	for _, item := range items {
		if text, isString := item.(string); isString {
			out = append(out, text)
		}
	}
	return out
}

func (p Payload[E]) Object(
	expr E,
) map[string]any {
	value, _ := p.Resolve(p.Decoded, expr)
	object, _ := value.(map[string]any)
	return object
}

func (p Payload[E]) JSON(
	expr E,
) []byte {
	value, _ := p.Resolve(p.Decoded, expr)
	if value == nil {
		return nil
	}
	if text, isString := value.(string); isString {
		return textBytes(text)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return encoded
}

func textBytes(text string) []byte {
	if text == "" {
		return nil
	}
	return []byte(text)
}

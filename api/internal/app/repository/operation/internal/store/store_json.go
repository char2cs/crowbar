package store

import "encoding/json"

func encode(
	value any,
) (
	text string,
	err error,
) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func encodeOptional[T any](
	value *T,
) (
	text string,
	err error,
) {
	if value == nil {
		return "", nil
	}
	return encode(value)
}

func decodeOptional[T any](
	text string,
) (
	value *T,
	err error,
) {
	if text == "" {
		return nil, nil
	}
	value = new(T)
	if err = json.Unmarshal([]byte(text), value); err != nil {
		return nil, err
	}
	return value, nil
}

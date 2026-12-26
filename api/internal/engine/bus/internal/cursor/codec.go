package cursor

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

var errNegative = errors.New("negative sequence")

func (c Cursor) Encode() (
	token string,
) {
	raw, err := json.Marshal(map[string]int64(c))
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func Decode(
	token string,
) (
	c Cursor,
	err error,
) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, &InvalidError{Cause: err}
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, &InvalidError{Cause: err}
	}
	for _, seq := range c {
		if seq < 0 {
			return nil, &InvalidError{Cause: errNegative}
		}
	}
	if c == nil {
		c = Cursor{}
	}
	return c, nil
}

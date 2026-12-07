package setting

import (
	"bytes"
	"encoding/json"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func bindBody(
	c *gin.Context,
) (
	parsed parsedBody,
	err error,
) {
	var in body
	if err := c.ShouldBindJSON(&in); err != nil {
		return parsedBody{}, problem.New(problem.InvalidArgument, "setting body must be {value, space?}")
	}
	raw, err := rawOf(in.Value)
	if err != nil {
		return parsedBody{}, err
	}
	return parsedBody{raw: raw, space: in.Space}, nil
}

func rawOf(
	value json.RawMessage,
) (
	raw string,
	err error,
) {
	trimmed := bytes.TrimSpace(value)
	if len(trimmed) == 0 {
		return "", problem.New(problem.InvalidArgument, "setting value is required")
	}
	switch trimmed[0] {
	case '"':
		return unquote(trimmed)
	case '{', '[', 'n':
		return "", problem.New(problem.InvalidArgument, "setting value must be a string, number or boolean")
	}
	return string(trimmed), nil
}

func unquote(
	quoted []byte,
) (
	raw string,
	err error,
) {
	if err := json.Unmarshal(quoted, &raw); err != nil {
		return "", problem.New(problem.InvalidArgument, "setting value is not a valid string")
	}
	return raw, nil
}

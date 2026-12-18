package capture

import (
	"encoding/json"
	"fmt"
)

const ContentTypeHeader = "Content-Type"

type Response struct {
	Status      int    `json:"status"`
	ContentType string `json:"contentType"`
	Body        []byte `json:"body"`
}

func (r Response) Encode() (
	[]byte,
	error,
) {
	raw, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("idempotency: encode response: %w", err)
	}
	return raw, nil
}

func Decode(
	raw []byte,
) (
	stored Response,
	err error,
) {
	if err = json.Unmarshal(raw, &stored); err != nil {
		return Response{}, fmt.Errorf("idempotency: decode response: %w", err)
	}
	return stored, nil
}

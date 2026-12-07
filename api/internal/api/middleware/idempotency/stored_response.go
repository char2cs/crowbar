package idempotency

import (
	"encoding/json"
	"fmt"
)

type storedResponse struct {
	Status      int    `json:"status"`
	ContentType string `json:"contentType"`
	Body        []byte `json:"body"`
}

func (r storedResponse) encode() (
	[]byte,
	error,
) {
	raw, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("idempotency: encode response: %w", err)
	}
	return raw, nil
}

func decodeResponse(
	raw []byte,
) (
	stored storedResponse,
	err error,
) {
	if err = json.Unmarshal(raw, &stored); err != nil {
		return storedResponse{}, fmt.Errorf("idempotency: decode response: %w", err)
	}
	return stored, nil
}

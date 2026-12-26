package client

import (
	"encoding/json"
	"fmt"
)

type Response struct {
	Status int
	Body   []byte
}

func (r Response) Data(
	dest any,
) error {
	var wrapped struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(r.Body, &wrapped); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if err := json.Unmarshal(wrapped.Data, dest); err != nil {
		return fmt.Errorf("decode response data: %w", err)
	}
	return nil
}

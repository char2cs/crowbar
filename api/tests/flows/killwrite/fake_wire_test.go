package killwrite_test

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func reply(
	w http.ResponseWriter,
	data any,
) error {
	if err := json.NewEncoder(w).Encode(map[string]any{"data": data}); err != nil {
		return fmt.Errorf("reply: %w", err)
	}
	return nil
}

func ack(
	w http.ResponseWriter,
) error {
	return reply(w, map[string]bool{"ok": true})
}

func decode[T any](
	r *http.Request,
) (
	body T,
	err error,
) {
	if err = json.NewDecoder(r.Body).Decode(&body); err != nil {
		return body, fmt.Errorf("decode: %w", err)
	}
	return body, nil
}

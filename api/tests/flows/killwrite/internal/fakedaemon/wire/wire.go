package wire

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func Reply(
	w http.ResponseWriter,
	data any,
) error {
	if err := json.NewEncoder(w).Encode(map[string]any{"data": data}); err != nil {
		return fmt.Errorf("reply: %w", err)
	}
	return nil
}

func Ack(
	w http.ResponseWriter,
) error {
	return Reply(w, map[string]bool{"ok": true})
}

func Decode[T any](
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

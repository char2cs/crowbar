package bootgate

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

const unencodable = `{"success":false,"error":"bootgate: the boot report cannot be encoded","code":"daemon_report_unencodable"}`

func writeJSON(
	w http.ResponseWriter,
	status int,
	body any,
) {
	b, err := json.Marshal(body)
	if err != nil {
		slog.Error("bootgate: encode response", "status", status, "error", err)
		status, b = http.StatusInternalServerError, []byte(unencodable)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(b); err != nil {
		slog.Debug("bootgate: write response: the client is gone", "status", status, "error", err)
	}
}

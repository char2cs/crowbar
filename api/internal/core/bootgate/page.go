package bootgate

import (
	"fmt"
	"html"
	"log/slog"
	"net/http"
)

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<meta name="color-scheme" content="light dark">
<title>Crowbar</title></head>
<body style="font:16px system-ui,sans-serif;max-width:32rem;margin:20vh auto;padding:0 16px">
<p>%s</p><p style="opacity:.6">%s</p><p>%s</p>
<script>setInterval(() => fetch("/v1/health").then((r) => r.json())
  .then((b) => { if (b.data && b.data.status === "ok") location.reload() }).catch(() => {}), 1000)</script>
</body></html>`

func pageWords(
	state State,
) [2]string {
	switch state {
	case StateMigrating:
		return [2]string{"Crowbar is updating your data… this page reloads by itself.", ""}
	case StateHalted:
		return [2]string{
			"Crowbar could not start.",
			"Fix the cause above and restart Crowbar. This page will reload once it is running.",
		}
	}
	return [2]string{}
}

func writePage(
	w http.ResponseWriter,
	rep Report,
) {
	words := pageWords(rep.State)
	body := fmt.Sprintf(page, html.EscapeString(words[0]), html.EscapeString(rep.Message), html.EscapeString(words[1]))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusServiceUnavailable)
	if _, err := w.Write([]byte(body)); err != nil {
		slog.Debug("bootgate: write page: the client is gone", "error", err)
	}
}

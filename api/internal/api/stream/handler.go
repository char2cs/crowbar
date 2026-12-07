package stream

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/middleware/origin"
)

const readLimit = 1024

type Handler struct {
	hub      HandlerHub
	keep     Keepalive
	upgrader websocket.Upgrader
}

func NewHandler(
	hub HandlerHub,
	keep Keepalive,
) *Handler {
	return &Handler{
		hub:  hub,
		keep: keep,
		upgrader: websocket.Upgrader{
			EnableCompression: true,
			CheckOrigin:       allowedOrigin,
		},
	}
}

func allowedOrigin(
	r *http.Request,
) (
	allowed bool,
) {
	o := r.Header.Get("Origin")
	if origin.Allowed(o, r.Host) {
		return true
	}
	slog.WarnContext(r.Context(), "stream: rejected cross-origin upgrade", "origin", o, "host", r.Host)
	return false
}

func (h *Handler) Stream(
	c *gin.Context,
) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(readLimit)
	h.serve(c, conn)
	if err := conn.Close(); err != nil {
		slog.DebugContext(c.Request.Context(), "stream: close", "err", err)
	}
}

func (h *Handler) serve(
	c *gin.Context,
	conn *websocket.Conn,
) {
	if err := h.keep.Arm(conn); err != nil {
		return
	}
	done := make(chan struct{})
	stopped := h.keep.Pings(conn, done)
	err := Serve(c.Request.Context(), handlerSocket{Conn: conn, write: h.keep.Write}, h.hub)
	slog.DebugContext(c.Request.Context(), "stream: connection ended", "err", err)
	close(done)
	<-stopped
}

package upgrade

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/middleware/origin"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/transport/keepalive"
)

const readLimit = 1024

type Handler struct {
	hub      transport.HandlerHub
	keep     keepalive.Keepalive
	upgrader websocket.Upgrader
}

func New(
	hub transport.HandlerHub,
	keep keepalive.Keepalive,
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
	socket, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	socket.SetReadLimit(readLimit)
	h.serve(c, socket)
	if err := socket.Close(); err != nil {
		slog.DebugContext(c.Request.Context(), "stream: close", "err", err)
	}
}

func (h *Handler) serve(
	c *gin.Context,
	socket *websocket.Conn,
) {
	if err := h.keep.Arm(socket); err != nil {
		return
	}
	done := make(chan struct{})
	stopped := h.keep.Pings(socket, done)
	err := transport.Serve(c.Request.Context(), handlerSocket{Conn: socket, write: h.keep.WriteTimeout()}, h.hub)
	slog.DebugContext(c.Request.Context(), "stream: connection ended", "err", err)
	close(done)
	<-stopped
}

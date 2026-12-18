package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/middleware/origin"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/keepalive"
)

const readLimit = 1024

type Handler interface {
	Stream(c *gin.Context)
}

type socketHandler struct {
	hub      dispatch.HandlerHub
	keep     keepalive.Keepalive
	upgrader websocket.Upgrader
}

func New(
	hub dispatch.HandlerHub,
	keep keepalive.Keepalive,
) Handler {
	return &socketHandler{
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

func (h *socketHandler) Stream(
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

func (h *socketHandler) serve(
	c *gin.Context,
	socket *websocket.Conn,
) {
	if err := h.keep.Arm(socket); err != nil {
		return
	}
	done := make(chan struct{})
	stopped := h.keep.Pings(socket, done)
	err := dispatch.Serve(c.Request.Context(), handlerSocket{Conn: socket, write: h.keep.WriteTimeout()}, h.hub)
	slog.DebugContext(c.Request.Context(), "stream: connection ended", "err", err)
	close(done)
	<-stopped
}

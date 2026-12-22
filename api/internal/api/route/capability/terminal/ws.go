package terminal

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/middleware/origin"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	terminalattachment "github.com/char2cs/crowbar/api/internal/app/access/terminal/attachment"
)

const (
	originHeader    = "Origin"
	readBuffer      = 4096
	writeBuffer     = 64 * 1024
	wsWriteWait     = 10 * time.Second
	wsPongWait      = 60 * time.Second
	wsPingPeriod    = 45 * time.Second
	sessionNotFound = "session not found"
)

func attachSession(attachment terminalattachment.Attachment) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		sid := c.Param(sessionIDParam)
		if !attachment.Exists(ctx, sid) {
			response.WriteErr(c, http.StatusNotFound, sessionNotFound)
			return
		}
		conn, err := upgradeSocket(c)
		if err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		defer response.CloseLogged(ctx, "terminal ws: close", conn)
		serveSocket(ctx, attachment, sid, conn)
	}
}

func upgradeSocket(
	c *gin.Context,
) (
	conn *websocket.Conn,
	err error,
) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  readBuffer,
		WriteBufferSize: writeBuffer,
		CheckOrigin:     checkOrigin,
	}
	return upgrader.Upgrade(c.Writer, c.Request, nil)
}

func checkOrigin(r *http.Request) bool {
	o := r.Header.Get(originHeader)
	if origin.Allowed(o, r.Host) {
		return true
	}
	slog.WarnContext(r.Context(), "terminal ws: rejected cross-origin upgrade",
		"origin", o, "host", r.Host)
	return false
}

func serveSocket(
	ctx context.Context,
	attachment terminalattachment.Attachment,
	sid string,
	conn *websocket.Conn,
) {
	if err := armPongDeadline(conn); err != nil {
		slog.WarnContext(ctx, "terminal ws: read deadline", "session_id", sid, "err", err)
		return
	}
	stop := make(chan struct{})
	defer close(stop)
	go pingUntil(conn, stop)
	if err := attachment.Attach(ctx, sid, conn, conn); err != nil {
		slog.WarnContext(ctx, "terminal ws: attach", "session_id", sid, "err", err)
	}
}

func armPongDeadline(conn *websocket.Conn) error {
	conn.SetPongHandler(func(string) error {
		return extendReadDeadline(conn)
	})
	return extendReadDeadline(conn)
}

func extendReadDeadline(conn *websocket.Conn) error {
	return conn.SetReadDeadline(time.Now().Add(wsPongWait))
}

func pingUntil(
	conn *websocket.Conn,
	stop <-chan struct{},
) {
	ticker := time.NewTicker(wsPingPeriod)
	defer ticker.Stop()
	for {
		if !pingRound(conn, stop, ticker.C) {
			return
		}
	}
}

func pingRound(
	conn *websocket.Conn,
	stop <-chan struct{},
	tick <-chan time.Time,
) (
	alive bool,
) {
	select {
	case <-stop:
		return false
	case <-tick:
		return writePing(conn)
	}
}

func writePing(conn *websocket.Conn) bool {
	deadline := time.Now().Add(wsWriteWait)
	return conn.WriteControl(websocket.PingMessage, nil, deadline) == nil
}

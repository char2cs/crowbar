package console

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/internal/api/middleware/origin"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/core/logring"
)

const (
	levelParam      = "level"
	sinceParam      = "since"
	defaultSince    = "0"
	decimalBase     = 10
	uintBitSize     = 64
	badLevelMessage = "level must be debug, info, warn or error"
	badSinceMessage = "since must be an unsigned integer"
)

var (
	ErrLevel = errors.New(badLevelMessage)
	ErrSince = errors.New(badSinceMessage)
)

type handler struct {
	ring logring.Ring
}

func (h handler) serve(c *gin.Context) {
	level, since, err := parseLogQuery(c)
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, err.Error())
		return
	}
	conn, err := upgrade(c)
	if err != nil {
		return
	}
	newLogSession(conn, h.ring.Stream(since, level)).run()
}

func upgrade(
	c *gin.Context,
) (
	conn *websocket.Conn,
	err error,
) {
	upgrader := websocket.Upgrader{CheckOrigin: allowedOrigin}
	return upgrader.Upgrade(c.Writer, c.Request, nil)
}

func allowedOrigin(r *http.Request) bool {
	return origin.Allowed(r.Header.Get("Origin"), r.Host)
}

func parseLogQuery(
	c *gin.Context,
) (
	level slog.Level,
	since uint64,
	err error,
) {
	level = slog.LevelInfo
	if raw := c.Query(levelParam); raw != "" {
		if levelErr := level.UnmarshalText([]byte(raw)); levelErr != nil {
			return level, 0, ErrLevel
		}
	}
	since, parseErr := strconv.ParseUint(c.DefaultQuery(sinceParam, defaultSince), decimalBase, uintBitSize)
	if parseErr != nil {
		return level, 0, ErrSince
	}
	return level, since, nil
}

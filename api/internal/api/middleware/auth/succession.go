package auth

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type succession struct {
	clients ClientRoster
	conns   *Conns
	now     func() time.Time
}

func (s succession) settle(
	c *gin.Context,
	client domainclient.Client,
	outdated []domainclient.Client,
) {
	if leaves(c, client) {
		return
	}
	for _, old := range outdated {
		s.end(c, old)
	}
}

func (s succession) end(
	c *gin.Context,
	old domainclient.Client,
) {
	if err := s.clients.Revoke(c.Request.Context(), old.ID, s.now()); err != nil {
		slog.Warn("auth: a replaced client keeps its key", "client", old.ID, "err", err)
		return
	}
	s.conns.Disconnect(old.ID)
}

func leaves(
	c *gin.Context,
	client domainclient.Client,
) bool {
	return c.Request.Method == http.MethodDelete && c.Param("id") == client.ID
}

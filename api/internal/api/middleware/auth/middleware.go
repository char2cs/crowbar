package auth

import (
	"net/http"
	"strings"
	"time"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	bearerPrefix = "Bearer "

	messageNotPaired    = "client is not paired"
	messageLookupFailed = "client lookup failed"
	messageConnUnusable = "connection unusable"
)

func Middleware(
	clients ClientRoster,
	conns *Conns,
	now func() time.Time,
) gin.HandlerFunc {
	successions := succession{clients: clients, conns: conns, now: now}
	return func(c *gin.Context) {
		if c.Request.TLS == nil {
			c.Next()
			return
		}
		token, ok := Bearer(c)
		if !ok {
			reject(c, http.StatusUnauthorized, messageNotPaired)
			return
		}
		tokenHash := domainclient.HashToken(token)
		client, outdated, err := lookup(c.Request.Context(), clients, tokenHash)
		if err != nil {
			reject(c, http.StatusInternalServerError, messageLookupFailed)
			return
		}
		if client == nil {
			reject(c, http.StatusUnauthorized, messageNotPaired)
			return
		}
		if err := middleware.LiftReadDeadline(c); err != nil {
			reject(c, http.StatusInternalServerError, messageConnUnusable)
			return
		}
		successions.settle(c, *client, outdated)
		admit(c, clients, conns, paired.Client{ID: client.ID, Name: client.Name}, tokenHash)
		c.Next()
	}
}

func Bearer(
	c *gin.Context,
) (
	token string,
	ok bool,
) {
	token, found := strings.CutPrefix(c.GetHeader("Authorization"), bearerPrefix)
	token = strings.TrimSpace(token)
	if !found || token == "" {
		return "", false
	}
	return token, true
}

func reject(
	c *gin.Context,
	status int,
	message string,
) {
	response.WriteErr(c, status, message)
	c.Abort()
}

func admit(
	c *gin.Context,
	clients ClientRoster,
	conns *Conns,
	client paired.Client,
	tokenHash string,
) {
	c.Request = c.Request.WithContext(paired.With(c.Request.Context(), client))
	c.Writer = &revocableWriter{
		ResponseWriter: c.Writer,
		request:        c.Request,
		clients:        clients,
		conns:          conns,
		clientID:       client.ID,
		tokenHash:      tokenHash,
	}
}

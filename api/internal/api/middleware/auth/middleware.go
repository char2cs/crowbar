package auth

import (
	"net/http"
	"strings"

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
	clients ClientLister,
	conns *Conns,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.TLS == nil {
			c.Next()
			return
		}
		tokenHash, ok := bearerHash(c)
		if !ok {
			reject(c, http.StatusUnauthorized, messageNotPaired)
			return
		}
		client, err := lookup(c.Request.Context(), clients, tokenHash)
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
		admit(c, clients, conns, paired.Client{ID: client.ID, Name: client.Name}, tokenHash)
		c.Next()
	}
}

func bearerHash(
	c *gin.Context,
) (
	tokenHash string,
	ok bool,
) {
	token, found := strings.CutPrefix(c.GetHeader("Authorization"), bearerPrefix)
	token = strings.TrimSpace(token)
	if !found || token == "" {
		return "", false
	}
	return domainclient.HashToken(token), true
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
	clients ClientLister,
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

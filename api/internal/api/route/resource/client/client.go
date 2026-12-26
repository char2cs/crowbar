package client

import (
	"time"

	"github.com/gin-gonic/gin"
)

const (
	pathClients = "/clients"
	pathClient  = "/clients/:id"
)

func Register(
	guarded *gin.RouterGroup,
	clients Roster,
	streams Streams,
	now func() time.Time,
) {
	guarded.GET(pathClients, list(clients))
	guarded.DELETE(pathClient, revoke(clients, streams, now))
}

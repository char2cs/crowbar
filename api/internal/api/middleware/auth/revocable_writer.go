package auth

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

type revocableWriter struct {
	gin.ResponseWriter
	request   *http.Request
	clients   ClientRoster
	conns     *Conns
	clientID  string
	tokenHash string
}

func (w *revocableWriter) Hijack() (
	net.Conn,
	*bufio.ReadWriter,
	error,
) {
	conn, rw, err := w.ResponseWriter.Hijack()
	if err != nil {
		return nil, nil, fmt.Errorf("auth: hijack: %w", err)
	}
	tracked := w.conns.track(w.clientID, conn)
	client, _, err := lookup(w.request.Context(), w.clients, w.tokenHash)
	if err == nil && client != nil {
		return tracked, rw, nil
	}
	return nil, nil, errors.Join(ErrClientRevoked, err, tracked.Close())
}

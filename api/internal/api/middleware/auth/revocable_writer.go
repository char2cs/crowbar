package auth

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

var ErrClientRevoked = errors.New("auth: client was revoked during the upgrade")

type revocableWriter struct {
	gin.ResponseWriter
	request   *http.Request
	clients   ClientLister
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
	client, err := lookup(w.request.Context(), w.clients, w.tokenHash)
	if err == nil && client != nil {
		return tracked, rw, nil
	}
	return nil, nil, errors.Join(ErrClientRevoked, err, tracked.Close())
}

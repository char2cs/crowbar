package idempotency

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency/internal/capture"
	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency/internal/flight"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	Header = "Idempotency-Key"

	LocalSocketScope = "local-socket"

	messageInProgress = "request with this idempotency key is still in progress"
	messageStore      = "idempotency store failed"
	messageStored     = "stored idempotent response is unreadable"
)

type Guard struct {
	store   Store
	caller  Caller
	flights *flight.Group
}

func New(
	store Store,
	caller Caller,
) *Guard {
	return &Guard{store: store, caller: caller, flights: flight.New()}
}

func (g *Guard) Handler() gin.HandlerFunc {
	return g.handle
}

func (g *Guard) handle(
	c *gin.Context,
) {
	key := c.GetHeader(Header)
	if key == "" || !mutating(c.Request.Method) {
		c.Next()
		return
	}
	ctx := c.Request.Context()
	client := g.client(ctx)
	release, err := g.flights.Enter(ctx, flight.Key{Client: client, Key: key})
	if err != nil {
		c.Abort()
		return
	}
	defer release()
	g.dispatch(c, client, key)
}

func (g *Guard) dispatch(
	c *gin.Context,
	client string,
	key string,
) {
	outcome, err := g.store.Reserve(c.Request.Context(), client, key)
	if err != nil {
		note(c, err)
		reject(c, http.StatusInternalServerError, messageStore)
		return
	}
	switch outcome.State {
	case Reserved:
		g.run(c, client, key)
	case Completed:
		replay(c, outcome.Result)
	case Pending:
		reject(c, http.StatusConflict, messageInProgress)
	default:
		reject(c, http.StatusInternalServerError, messageStore)
	}
}

func (g *Guard) run(
	c *gin.Context,
	client string,
	key string,
) {
	recorder := &capture.Writer{ResponseWriter: c.Writer}
	c.Writer = recorder
	c.Next()
	raw, err := recorder.Response().Encode()
	if err != nil {
		note(c, err)
		return
	}
	finished := context.WithoutCancel(c.Request.Context())
	note(c, g.store.Complete(finished, client, key, raw))
}

func (g *Guard) client(
	ctx context.Context,
) string {
	client, ok := g.caller(ctx)
	if !ok {
		return LocalSocketScope
	}
	return client
}

func replay(
	c *gin.Context,
	raw []byte,
) {
	stored, err := capture.Decode(raw)
	if err != nil {
		note(c, err)
		reject(c, http.StatusInternalServerError, messageStored)
		return
	}
	if stored.ContentType != "" {
		c.Header(capture.ContentTypeHeader, stored.ContentType)
	}
	c.Status(stored.Status)
	_, err = c.Writer.Write(stored.Body)
	note(c, err)
	c.Abort()
}

func note(
	c *gin.Context,
	err error,
) {
	if err == nil {
		return
	}
	c.Errors = append(c.Errors, &gin.Error{Err: err, Type: gin.ErrorTypePrivate})
}

func reject(
	c *gin.Context,
	status int,
	message string,
) {
	response.WriteErr(c, status, message)
	c.Abort()
}

func mutating(
	method string,
) bool {
	return method == http.MethodPost || method == http.MethodPatch || method == http.MethodDelete
}

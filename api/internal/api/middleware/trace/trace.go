package trace

import (
	"context"
	"crypto/rand"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	Header = "X-Trace-Id"

	maxIDLength = 64
)

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := incoming(c.GetHeader(Header))
		c.Request = c.Request.WithContext(WithTraceID(c.Request.Context(), id))
		c.Header(Header, id.String())
		c.Next()
	}
}

func incoming(
	raw string,
) domain.TraceID {
	id, err := domain.NewTraceID(raw)
	if err != nil || !wellFormed(raw) {
		return mint()
	}
	return id
}

func wellFormed(
	raw string,
) bool {
	if len(raw) > maxIDLength {
		return false
	}
	for _, r := range raw {
		if !isIDRune(r) {
			return false
		}
	}
	return true
}

func isIDRune(
	r rune,
) bool {
	isLetter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	isDigit := r >= '0' && r <= '9'
	return isLetter || isDigit || r == '-' || r == '_' || r == '.'
}

func mint() domain.TraceID {
	return domain.TraceID(rand.Text())
}

func WithTraceID(
	ctx context.Context,
	id domain.TraceID,
) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

func FromContext(
	ctx context.Context,
) (
	domain.TraceID,
	bool,
) {
	id, ok := ctx.Value(contextKey{}).(domain.TraceID)
	return id, ok
}

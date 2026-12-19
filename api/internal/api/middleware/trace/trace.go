package trace

import (
	"crypto/rand"

	"github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/gin-gonic/gin"
)

const (
	Header = "X-Trace-Id"

	maxIDLength = 64
)

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := incoming(c.GetHeader(Header))
		c.Request = c.Request.WithContext(trace.WithID(c.Request.Context(), id))
		c.Header(Header, id.String())
		c.Next()
	}
}

func incoming(
	raw string,
) trace.ID {
	id, err := trace.NewID(raw)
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

func mint() trace.ID {
	return trace.ID(rand.Text())
}

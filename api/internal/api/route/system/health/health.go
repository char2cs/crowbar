package health

import (
	"context"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
)

const (
	statusOK           = "ok"
	deadLettersKey     = "chatDeadLetters"
	countFailedMessage = "health: count chat dead letters"
)

func Register(
	rg *gin.RouterGroup,
	deadLetters DeadLetters,
) {
	rg.GET("/health", check(deadLetters))
}

func check(
	deadLetters DeadLetters,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.WriteQueryOK(c, report(c.Request.Context(), deadLetters))
	}
}

func report(
	ctx context.Context,
	deadLetters DeadLetters,
) (data gin.H) {
	data = gin.H{
		"status":  statusOK,
		"version": metadata.GetVersion(),
		"pid":     os.Getpid(),
	}
	count, err := deadLetters.DeadLetterCount(ctx)
	if err != nil {
		slog.WarnContext(ctx, countFailedMessage, "err", err)
		return data
	}
	data[deadLettersKey] = count
	return data
}

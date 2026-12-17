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
	rg.GET("/health", check(metadata.GetVersion(), deadLetters))
}

func check(
	version string,
	deadLetters DeadLetters,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		response.WriteQueryOK(c, report(c.Request.Context(), version, deadLetters))
	}
}

func report(
	ctx context.Context,
	version string,
	deadLetters DeadLetters,
) (data gin.H) {
	data = gin.H{
		"status":  statusOK,
		"version": version,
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

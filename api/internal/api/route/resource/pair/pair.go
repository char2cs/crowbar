package pair

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/pair/internal/limiter"
)

const (
	pathRedeem   = "/pair"
	pathMintCode = "/pair/code"
	redeemLimit  = 5
	redeemWindow = time.Minute
)

func RegisterOpen(
	open *gin.RouterGroup,
	codes Codes,
	now func() time.Time,
) {
	gate := limiter.New(redeemLimit, redeemWindow, now)
	open.POST(pathRedeem, gate.Handle, redeem(codes, now))
}

func RegisterGuarded(
	guarded *gin.RouterGroup,
	codes Codes,
	access Access,
	now func() time.Time,
) {
	guarded.POST(pathMintCode, mint(codes, access, now))
}

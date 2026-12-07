package pair

import (
	"time"

	"github.com/gin-gonic/gin"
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
	limiter := newSourceLimiter(redeemLimit, redeemWindow, now)
	open.POST(pathRedeem, limiter.handle, redeem(codes, now))
}

func RegisterGuarded(
	guarded *gin.RouterGroup,
	codes Codes,
	access Access,
	now func() time.Time,
) {
	guarded.POST(pathMintCode, mint(codes, access, now))
}

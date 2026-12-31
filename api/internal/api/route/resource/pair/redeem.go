package pair

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/middleware/auth"
	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
)

const (
	maxRedeemBodyBytes = 4 << 10
	msgCodeInvalid     = "pairing code is not valid"
	msgRequestTooLarge = "pairing request is too large"
)

func redeem(
	codes Codes,
	now func() time.Time,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRedeemBodyBytes)
		var req struct {
			Code string `json:"code" binding:"required"`
			Name string `json:"name" binding:"max=64"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			writeBindFailure(c, err)
			return
		}
		held, _ := auth.Bearer(c)
		request := pairing.Request{Code: req.Code, Name: req.Name, Held: held}
		token, client, computer, err := codes.Redeem(c.Request.Context(), request, now())
		if err != nil {
			writeRedeemFailure(c, err)
			return
		}
		response.WriteQueryOK(c, gin.H{"token": token, "clientId": client.ID, "name": computer})
	}
}

func writeBindFailure(
	c *gin.Context,
	err error,
) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		response.WriteErr(c, http.StatusRequestEntityTooLarge, msgRequestTooLarge)
		return
	}
	response.WriteErr(c, http.StatusBadRequest, err.Error())
}

func writeRedeemFailure(
	c *gin.Context,
	err error,
) {
	if isInvalidCode(err) {
		response.WriteErr(c, http.StatusUnauthorized, msgCodeInvalid)
		return
	}
	response.WriteErr(c, http.StatusInternalServerError, err.Error())
}

func isInvalidCode(
	err error,
) bool {
	return errors.Is(err, pairing.ErrNoCode) ||
		errors.Is(err, pairing.ErrBadCode) ||
		errors.Is(err, pairing.ErrCodeExpired)
}

package pair

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/char2cs/crowbar/api/internal/api/middleware/paired"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
)

const msgDeviceConnectionsOff = "device connections are off, so no device can reach this " +
	"daemon to pair: turn on Allow device connections in Settings, or serve it on a non-loopback tcp:// address"

func mint(
	codes Codes,
	access Access,
	now func() time.Time,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		st := access.Status()
		if !st.Enabled {
			response.WriteErr(c, http.StatusConflict, msgDeviceConnectionsOff)
			return
		}
		at := now()
		code, err := codes.Mint(at)
		if err != nil {
			response.WriteErr(c, http.StatusInternalServerError, err.Error())
			return
		}
		logMintOverTLS(c)
		answer := gin.H{
			"code":              code,
			"serverFingerprint": st.Fingerprint,
			"addresses":         st.Reachable,
			"expiresAt":         at.Add(pairing.CodeTTL).UTC().Format(time.RFC3339),
		}
		describe(c, codes, answer, code, st)
		response.WriteQueryOK(c, answer)
	}
}

func describe(
	c *gin.Context,
	codes Codes,
	answer gin.H,
	code string,
	st coreexposure.Status,
) {
	name, link, picture, err := codes.Describe(c.Request.Context(), code, st.Digest, st.Reachable)
	if err != nil {
		slog.Warn("pairing: no code to scan", "component", "pairing", "err", err)
		return
	}
	answer["name"] = name
	if len(picture) == 0 {
		return
	}
	answer["link"], answer["picture"] = link, picture
}

func logMintOverTLS(
	c *gin.Context,
) {
	by, remote := paired.From(c.Request.Context())
	if !remote {
		return
	}
	slog.Info("pairing: code minted over TLS", "component", "pairing", "client", by.ID, "name", by.Name)
}

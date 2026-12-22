package relay

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
)

const (
	mcpPath     = "/relays/:relay/mcp/:server"
	serverParam = "server"
	rpcRequired = "body must carry an rpc message"
	badToken    = "token not accepted"
)

func Register(
	rg *gin.RouterGroup,
	access Access,
) {
	rg.POST(mcpPath, serve(access))
}

func serve(access Access) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in body
		if err := c.ShouldBindJSON(&in); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		if len(in.RPC) == 0 {
			response.WriteErr(c, http.StatusBadRequest, rpcRequired)
			return
		}
		out, err := access.Relay(c.Request.Context(), mcpview.Request{
			Token:     in.Token,
			Server:    c.Param(serverParam),
			SessionID: in.Session,
			Body:      in.RPC,
		})
		if errors.Is(err, mcpaccess.ErrUnauthorized) {
			response.WriteErr(c, http.StatusUnauthorized, badToken)
			return
		}
		if err != nil {
			response.Fail(c, err)
			return
		}
		if !out.Send {
			response.WriteNoContent(c)
			return
		}
		response.WriteQueryOK(c, reply{RPC: out.Body, Session: out.SessionID})
	}
}

package response

import "github.com/gin-gonic/gin"

type mutationData struct {
	ID     string `json:"id"`
	Notice string `json:"notice,omitempty"`
}

func WriteMutationOK(
	c *gin.Context,
	status int,
	id string,
) {
	WriteMutationNotice(c, status, id, "")
}

func WriteMutationNotice(
	c *gin.Context,
	status int,
	id string,
	notice string,
) {
	c.JSON(
		status,
		Envelope{
			Success: true,
			Data: mutationData{
				ID:     id,
				Notice: notice,
			},
		},
	)
}

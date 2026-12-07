package response

import "github.com/gin-gonic/gin"

type mutationData struct {
	ID string `json:"id"`
}

func WriteMutationOK(
	c *gin.Context,
	status int,
	id string,
) {
	c.JSON(
		status,
		Envelope{
			Success: true,
			Data: mutationData{
				ID: id,
			},
		},
	)
}

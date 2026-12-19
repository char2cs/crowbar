package descriptor

import (
	"github.com/gin-gonic/gin"

	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/provider"
)

const pathDescriptors = "/providers/descriptors"

func Register(
	guarded *gin.RouterGroup,
	descriptors usecase.Descriptors,
) {
	guarded.GET(pathDescriptors, reports(descriptors))
	guarded.POST(pathDescriptors, upload(descriptors))
}

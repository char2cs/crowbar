package descriptor

import (
	"github.com/gin-gonic/gin"

	domaindescriptor "github.com/char2cs/crowbar/api/internal/app/usecase/provider/descriptor"
)

const pathDescriptors = "/providers/descriptors"

func Register(
	guarded *gin.RouterGroup,
	descriptors domaindescriptor.Descriptors,
) {
	guarded.GET(pathDescriptors, reports(descriptors))
	guarded.POST(pathDescriptors, upload(descriptors))
}

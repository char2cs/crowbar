package descriptor

import (
	"github.com/gin-gonic/gin"

	domaindescriptor "github.com/char2cs/crowbar/api/internal/app/usecase/provider/descriptor"
)

const (
	pathDescriptors = "/providers/descriptors"
	pathDescriptor  = "/providers/descriptors/:id"
	idParam         = "id"
)

func Register(
	guarded *gin.RouterGroup,
	descriptors domaindescriptor.Descriptor,
) {
	guarded.GET(pathDescriptors, reports(descriptors))
	guarded.POST(pathDescriptors, upload(descriptors))
	guarded.DELETE(pathDescriptor, remove(descriptors))
}

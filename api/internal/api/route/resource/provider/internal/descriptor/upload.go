package descriptor

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/descriptor"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const maxDescriptorBytes = 1 << 20

func upload(
	descriptors descriptor.Descriptors,
) (
	handler gin.HandlerFunc,
) {
	return func(c *gin.Context) {
		raw, ok := readDescriptor(c)
		if !ok {
			return
		}
		install(c, descriptors, raw)
	}
}

func install(
	c *gin.Context,
	descriptors descriptor.Descriptors,
	raw []byte,
) {
	ctx := c.Request.Context()
	id, err := descriptors.UploadDescriptor(ctx, raw)
	if err != nil {
		response.Fail(c, err)
		return
	}
	found, err := descriptors.Descriptors(ctx)
	if err != nil {
		response.Fail(c, err)
		return
	}
	for _, report := range found {
		if report.ID == id {
			response.WriteQueryOK(c, report)
			return
		}
	}
	response.Fail(c, problem.New(problem.Internal, fmt.Sprintf("descriptor %s installed but has no report", id)))
}

func readDescriptor(
	c *gin.Context,
) (
	raw []byte,
	ok bool,
) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxDescriptorBytes)
	raw, err := io.ReadAll(c.Request.Body)
	if err == nil {
		return raw, true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		response.WriteErr(c, http.StatusRequestEntityTooLarge, "Descriptor must be under 1 MB")
		return nil, false
	}
	response.WriteErr(c, http.StatusBadRequest, "Descriptor must be a YAML file under 1 MB")
	return nil, false
}

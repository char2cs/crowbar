package attachment

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	maxAttachmentBytes = 25 << 20
	jsonContentType    = "application/json"
	formIDField        = "id"
	formFileField      = "file"
)

type attachmentSource struct {
	id   string
	name string
	data []byte
}

func readSource(
	c *gin.Context,
) (
	source attachmentSource,
	err error,
) {
	if strings.HasPrefix(c.ContentType(), jsonContentType) {
		return sourceFromPath(c)
	}
	return sourceFromMultipart(c)
}

func sourceFromMultipart(
	c *gin.Context,
) (
	source attachmentSource,
	err error,
) {
	id := c.Request.FormValue(formIDField)
	if id == "" {
		return attachmentSource{}, ErrAttachmentIDRequired
	}
	file, header, err := c.Request.FormFile(formFileField)
	if err != nil {
		return attachmentSource{}, ErrFileFieldRequired
	}
	defer response.CloseLogged(c.Request.Context(), "thread attachments: close the upload", file)
	data, err := readBounded(file)
	if err != nil {
		return attachmentSource{}, err
	}
	return attachmentSource{id: id, name: header.Filename, data: data}, nil
}

func sourceFromPath(
	c *gin.Context,
) (
	source attachmentSource,
	err error,
) {
	var body struct {
		Path string `json:"path"`
		ID   string `json:"id"`
	}
	bindErr := c.ShouldBindJSON(&body)
	incomplete := body.Path == "" || body.ID == ""
	if bindErr != nil || incomplete {
		return attachmentSource{}, ErrPathAndIDRequired
	}
	file, err := openRegular(body.Path)
	if err != nil {
		return attachmentSource{}, err
	}
	defer response.CloseLogged(c.Request.Context(), "thread attachments: close the file", file)
	data, err := readBounded(file)
	if err != nil {
		return attachmentSource{}, err
	}
	return attachmentSource{id: body.ID, name: filepath.Base(body.Path), data: data}, nil
}

func openRegular(
	path string,
) (
	file *os.File,
	err error,
) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, ErrAttachmentUnreadable
	}
	if info.IsDir() {
		return nil, ErrAttachmentIsDirectory
	}
	if info.Size() > maxAttachmentBytes {
		return nil, ErrAttachmentTooLarge
	}
	file, err = os.Open(filepath.Clean(path))
	if err != nil {
		return nil, ErrAttachmentUnreadable
	}
	return file, nil
}

func readBounded(
	r io.Reader,
) (
	data []byte,
	err error,
) {
	data, err = io.ReadAll(io.LimitReader(r, maxAttachmentBytes+1))
	if err != nil {
		return nil, fmt.Errorf("thread attachments: read upload: %w", err)
	}
	if len(data) > maxAttachmentBytes {
		return nil, ErrAttachmentTooLarge
	}
	return data, nil
}

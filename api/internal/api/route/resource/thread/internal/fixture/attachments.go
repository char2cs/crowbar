package fixture

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type Attachments struct {
	Uploaded    usecase.UploadRequest
	Aborted     [2]string
	Data        []byte
	ContentType string
	Err         error
}

func (f *Attachments) Upload(
	req usecase.UploadRequest,
) (
	stored model.ThreadAttachmentView,
	err error,
) {
	f.Uploaded = req
	return model.ThreadAttachmentView{Ref: req.ID, FileName: req.Name, Size: len(req.Data)}, f.Err
}

func (f *Attachments) Get(
	_ string,
	_ string,
) (
	data []byte,
	contentType string,
	err error,
) {
	return f.Data, f.ContentType, f.Err
}

func (f *Attachments) Abort(
	id string,
	uploadID string,
) error {
	f.Aborted = [2]string{id, uploadID}
	return f.Err
}

type Uploads struct {
	Began     [4]string
	BeganSize int64
	Offset    int64
	Chunk     string
	Completed [3]string
	Size      int64
	Received  int64
	Err       error
}

func (f *Uploads) Begin(
	id string,
	uploadID string,
	fileName string,
	size int64,
) (
	offset int64,
	err error,
) {
	f.Began = [4]string{id, uploadID, fileName}
	f.BeganSize = size
	return f.Received, f.Err
}

func (f *Uploads) Append(
	_ string,
	_ string,
	offset int64,
	chunk io.Reader,
) (
	next int64,
	err error,
) {
	body, err := io.ReadAll(chunk)
	if err != nil {
		return 0, err
	}
	f.Offset = offset
	f.Chunk = string(body)
	return offset + int64(len(body)), f.Err
}

func (f *Uploads) Complete(
	id string,
	uploadID string,
	fileName string,
	size int64,
) (
	stored model.ThreadAttachmentView,
	err error,
) {
	f.Completed = [3]string{id, uploadID, fileName}
	f.Size = size
	return model.ThreadAttachmentView{Ref: uploadID, FileName: fileName, Size: int(size)}, f.Err
}

package attachment

import (
	"io"

	stored "github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
)

type keeping struct {
	files stored.Service
}

func (k keeping) Upload(
	threadID string,
	uploadID string,
	originalName string,
	data []byte,
) (
	stored.StoredAttachment,
	error,
) {
	return k.files.Upload(threadID, uploadID, originalName, data)
}

func (k keeping) Begin(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	int64,
	error,
) {
	return k.files.Begin(threadID, uploadID, originalName, size)
}

func (k keeping) Append(
	threadID string,
	uploadID string,
	offset int64,
	chunk io.Reader,
) (
	int64,
	error,
) {
	return k.files.Append(threadID, uploadID, offset, chunk)
}

func (k keeping) Complete(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	stored.StoredAttachment,
	error,
) {
	return k.files.Complete(threadID, uploadID, originalName, size)
}

func (k keeping) Abort(
	threadID string,
	uploadID string,
) error {
	return k.files.Abort(threadID, uploadID)
}

func (k keeping) Get(
	threadID string,
	fileName string,
) (
	[]byte,
	string,
	error,
) {
	return k.files.Get(threadID, fileName)
}

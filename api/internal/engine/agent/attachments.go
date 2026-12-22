package agent

import (
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
)

type Attachments struct {
	service attachment.Service
}

func newAttachments(
	stage *graph.Built,
) *Attachments {
	return &Attachments{service: stage.Spawn.Attachments}
}

func (a *Attachments) Upload(
	threadID string,
	uploadID string,
	originalName string,
	data []byte,
) (
	StoredAttachment,
	error,
) {
	return a.service.Upload(threadID, uploadID, originalName, data)
}

func (a *Attachments) Begin(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	int64,
	error,
) {
	return a.service.Begin(threadID, uploadID, originalName, size)
}

func (a *Attachments) Append(
	threadID string,
	uploadID string,
	offset int64,
	chunk io.Reader,
) (
	int64,
	error,
) {
	return a.service.Append(threadID, uploadID, offset, chunk)
}

func (a *Attachments) Complete(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	StoredAttachment,
	error,
) {
	return a.service.Complete(threadID, uploadID, originalName, size)
}

func (a *Attachments) Abort(
	threadID string,
	uploadID string,
) error {
	return a.service.Abort(threadID, uploadID)
}

func (a *Attachments) Get(
	threadID string,
	fileName string,
) (
	[]byte,
	string,
	error,
) {
	return a.service.Get(threadID, fileName)
}

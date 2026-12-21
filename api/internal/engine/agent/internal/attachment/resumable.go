package attachment

import "io"

type Resumable interface {
	Begin(
		threadID string,
		uploadID string,
		originalName string,
		size int64,
	) (
		received int64,
		err error,
	)
	Append(
		threadID string,
		uploadID string,
		offset int64,
		chunk io.Reader,
	) (
		received int64,
		err error,
	)
	Complete(
		threadID string,
		uploadID string,
		originalName string,
		size int64,
	) (
		StoredAttachment,
		error,
	)
}

package spy

import (
	"fmt"
	"io"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Files struct {
	Err    error
	Calls  []string
	Data   []byte
	Stored agent.StoredAttachment
}

func (f *Files) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *Files) Upload(
	threadID string,
	uploadID string,
	originalName string,
	data []byte,
) (
	agent.StoredAttachment,
	error,
) {
	return f.Stored, f.record("upload %s %s %s %d", threadID, uploadID, originalName, len(data))
}

func (f *Files) Get(
	threadID string,
	fileName string,
) (
	[]byte,
	string,
	error,
) {
	return f.Data, "text/plain", f.record("read %s %s", threadID, fileName)
}

func (f *Files) Abort(
	threadID string,
	uploadID string,
) error {
	return f.record("abort %s %s", threadID, uploadID)
}

func (f *Files) Begin(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	int64,
	error,
) {
	return size, f.record("begin %s %s %s %d", threadID, uploadID, originalName, size)
}

func (f *Files) Append(
	threadID string,
	uploadID string,
	offset int64,
	chunk io.Reader,
) (
	int64,
	error,
) {
	body, _ := io.ReadAll(chunk)
	return offset + int64(len(body)), f.record("append %s %s %d", threadID, uploadID, offset)
}

func (f *Files) Complete(
	threadID string,
	uploadID string,
	originalName string,
	size int64,
) (
	agent.StoredAttachment,
	error,
) {
	return f.Stored, f.record("complete %s %s %s %d", threadID, uploadID, originalName, size)
}

package thread_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread"
	"github.com/char2cs/crowbar/api/internal/app/model"
	providerslash "github.com/char2cs/crowbar/api/internal/app/usecase/provider/slash"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	threadattachment "github.com/char2cs/crowbar/api/internal/app/usecase/thread/attachment"
)

const uploadID = "up-1"

type fakeAttachments struct {
	uploaded    threadattachment.UploadRequest
	aborted     [2]string
	data        []byte
	contentType string
	err         error
}

func (f *fakeAttachments) Upload(
	req threadattachment.UploadRequest,
) (
	stored model.ThreadAttachmentView,
	err error,
) {
	f.uploaded = req
	return model.ThreadAttachmentView{Ref: req.ID, FileName: req.Name, Size: len(req.Data)}, f.err
}

func (f *fakeAttachments) Get(
	_ string,
	_ string,
) (
	data []byte,
	contentType string,
	err error,
) {
	return f.data, f.contentType, f.err
}

func (f *fakeAttachments) Abort(
	id string,
	uploadID string,
) error {
	f.aborted = [2]string{id, uploadID}
	return f.err
}

type fakeUploads struct {
	began     [4]string
	beganSize int64
	offset    int64
	chunk     string
	completed [3]string
	size      int64
	received  int64
	err       error
}

func (f *fakeUploads) Begin(
	id string,
	uploadID string,
	fileName string,
	size int64,
) (
	offset int64,
	err error,
) {
	f.began = [4]string{id, uploadID, fileName}
	f.beganSize = size
	return f.received, f.err
}

func (f *fakeUploads) Append(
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
	f.offset = offset
	f.chunk = string(body)
	return offset + int64(len(body)), f.err
}

func (f *fakeUploads) Complete(
	id string,
	uploadID string,
	fileName string,
	size int64,
) (
	stored model.ThreadAttachmentView,
	err error,
) {
	f.completed = [3]string{id, uploadID, fileName}
	f.size = size
	return model.ThreadAttachmentView{Ref: uploadID, FileName: fileName, Size: int(size)}, f.err
}

func mount(
	t *testing.T,
	threads usecase.Usecase,
	slash providerslash.Slash,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	thread.Register(engine.Group("/v1"), threads, slash)
	return engine
}

func attachmentEngine(
	t *testing.T,
	attachments *fakeAttachments,
	uploads *fakeUploads,
) *gin.Engine {
	t.Helper()
	return mount(t, usecase.Usecase{
		Reads:       newFake(),
		Attachments: attachments,
		Uploads:     uploads,
	}, nil)
}

func serveAs(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
	contentType string,
	body io.Reader,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1/spaces/"+spaceID+"/threads"+path, body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func TestRegisterMountsAttachmentRoutes(t *testing.T) {
	base := "/" + threadID + "/attachments"
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"begin upload", http.MethodPost, base + "/uploads", `{"id":"a","fileName":"f.txt"}`, http.StatusOK},
		{"append upload", http.MethodPut, base + "/uploads/" + uploadID + "?offset=0", "x", http.StatusOK},
		{"complete upload", http.MethodPost, base + "/uploads/" + uploadID + "/complete", `{"fileName":"f.txt"}`, http.StatusCreated},
		{"abort upload", http.MethodDelete, base + "/uploads/" + uploadID, "", http.StatusNoContent},
		{"get attachment", http.MethodGet, base + "/f.txt", "", http.StatusOK},
		{"head attachment", http.MethodHead, base + "/f.txt", "", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := attachmentEngine(t, &fakeAttachments{}, &fakeUploads{})

			rec := serveAs(t, engine, tt.method, tt.path, "application/json", strings.NewReader(tt.body))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
		})
	}
}

func TestAttachmentRoutesRefuseThreadOfAnotherSpace(t *testing.T) {
	base := "/" + threadID + "/attachments"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"upload", http.MethodPost, base, `{"path":"/x","id":"a"}`},
		{"begin upload", http.MethodPost, base + "/uploads", `{"id":"a","fileName":"f.txt"}`},
		{"append upload", http.MethodPut, base + "/uploads/" + uploadID + "?offset=0", "x"},
		{"complete upload", http.MethodPost, base + "/uploads/" + uploadID + "/complete", `{"fileName":"f.txt"}`},
		{"abort upload", http.MethodDelete, base + "/uploads/" + uploadID, ""},
		{"get attachment", http.MethodGet, base + "/f.txt", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reads := newFake()
			reads.records[threadID] = model.ThreadView{ID: threadID, Space: "other"}
			attachments := &fakeAttachments{}
			uploads := &fakeUploads{}
			engine := mount(t, usecase.Usecase{Reads: reads, Attachments: attachments, Uploads: uploads}, nil)

			rec := serveAs(t, engine, tt.method, tt.path, "application/json", strings.NewReader(tt.body))

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.Empty(t, attachments.uploaded.ID)
			require.Empty(t, uploads.began[0])
		})
	}
}

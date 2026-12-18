package chunk_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/thread/internal/chunk"
	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

const (
	surfaceTerminal = "terminal"
	surfaceChat     = "chat"
	spaceID         = "space-1"
	threadID        = "4f1c2c0e-6b1f-4a8e-9d5f-0c1f7a1b2c3d"
)

var errEngine = errors.New("engine failed")

type fakeThreads struct {
	created   map[string]model.ThreadView
	creates   int
	records   map[string]model.ThreadView
	snapshots map[string]model.ThreadView
	renamed   [3]string
	level     [2]string
	selected  [3]string
	moved     usecase.MoveRequest
	cancelled [2]string
	deleted   string
	retried   string
	retryErr  error
	taken     []string
	surface   string
	err       error
	mutateErr error
}

func newFake() *fakeThreads {
	view := model.ThreadView{ID: threadID, Space: spaceID, Title: "Fix"}
	return &fakeThreads{
		created:   map[string]model.ThreadView{},
		records:   map[string]model.ThreadView{threadID: view},
		snapshots: map[string]model.ThreadView{threadID: view},
	}
}

func (f *fakeThreads) Get(
	_ context.Context,
	id string,
) (
	view model.ThreadView,
	err error,
) {
	if f.err != nil {
		return model.ThreadView{}, f.err
	}
	return f.records[id], nil
}

func (f *fakeThreads) List(
	_ context.Context,
	_ string,
) (
	views []model.ThreadView,
	err error,
) {
	if f.err != nil {
		return nil, f.err
	}
	for _, record := range f.records {
		views = append(views, record)
	}
	return views, nil
}

func (f *fakeThreads) Snapshot(
	_ context.Context,
	id string,
) (
	snapshot model.ThreadView,
	err error,
) {
	if f.err != nil {
		return model.ThreadView{}, f.err
	}
	return f.snapshots[id], nil
}

func serve(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1/spaces/"+spaceID+"/threads"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

const uploadID = "up-1"

type fakeAttachments struct {
	uploaded    usecase.UploadRequest
	aborted     [2]string
	data        []byte
	contentType string
	err         error
}

func (f *fakeAttachments) Upload(
	req usecase.UploadRequest,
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
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	chunk.Register(engine.Group("/v1"), threads)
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
	})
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

func TestRegisterMountsChunkRoutes(t *testing.T) {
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := attachmentEngine(t, &fakeAttachments{}, &fakeUploads{})

			rec := serveAs(t, engine, tt.method, tt.path, "application/json", strings.NewReader(tt.body))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
		})
	}
}

func TestChunkRoutesRefuseThreadOfAnotherSpace(t *testing.T) {
	base := "/" + threadID + "/attachments"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{"begin upload", http.MethodPost, base + "/uploads", `{"id":"a","fileName":"f.txt"}`},
		{"append upload", http.MethodPut, base + "/uploads/" + uploadID + "?offset=0", "x"},
		{"complete upload", http.MethodPost, base + "/uploads/" + uploadID + "/complete", `{"fileName":"f.txt"}`},
		{"abort upload", http.MethodDelete, base + "/uploads/" + uploadID, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reads := newFake()
			reads.records[threadID] = model.ThreadView{ID: threadID, Space: "other"}
			attachments := &fakeAttachments{}
			uploads := &fakeUploads{}
			engine := mount(t, usecase.Usecase{Reads: reads, Attachments: attachments, Uploads: uploads})

			rec := serveAs(t, engine, tt.method, tt.path, "application/json", strings.NewReader(tt.body))

			require.Equal(t, http.StatusNotFound, rec.Code)
			require.Empty(t, attachments.uploaded.ID)
			require.Empty(t, uploads.began[0])
		})
	}
}

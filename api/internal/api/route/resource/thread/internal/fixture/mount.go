package fixture

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/app/model"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	SurfaceTerminal = "terminal"
	SurfaceChat     = "chat"
	SpaceID         = "space-1"
	ThreadID        = "4f1c2c0e-6b1f-4a8e-9d5f-0c1f7a1b2c3d"
)

var (
	ErrEngine = errors.New("engine failed")
	ErrBusy   = problem.New(problem.ChatBusy, "chat is busy")
)

func NewThreads() *Threads {
	view := model.ThreadView{ID: ThreadID, Space: SpaceID, Title: "Fix"}
	return &Threads{
		Created:   map[string]model.ThreadView{},
		Records:   map[string]model.ThreadView{ThreadID: view},
		Snapshots: map[string]model.ThreadView{ThreadID: view},
	}
}

func Wire(threads *Threads) usecase.Usecase {
	return usecase.Usecase{
		Creation:  threads,
		Retries:   threads,
		Reads:     threads,
		Edits:     threads,
		Surface:   threads,
		Structure: threads,
	}
}

func WireRuns(
	threads *Threads,
	runs *Runs,
) usecase.Usecase {
	wired := usecase.Usecase{Reads: threads}
	wired.Prompts = runs
	wired.Answers = runs
	wired.Halts = runs
	wired.Sessions = runs
	return wired
}

func WireFeeds(
	threads *Threads,
	feeds *Feeds,
	artifacts *Artifacts,
) usecase.Usecase {
	return usecase.Usecase{Reads: threads, Feeds: feeds, Artifacts: artifacts}
}

func WireAttachments(
	threads *Threads,
	attachments *Attachments,
	uploads *Uploads,
) usecase.Usecase {
	return usecase.Usecase{Reads: threads, Attachments: attachments, Uploads: uploads}
}

func Mount(
	t *testing.T,
	register func(*gin.RouterGroup, usecase.Usecase),
	threads usecase.Usecase,
	middleware ...gin.HandlerFunc,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(middleware...)
	register(engine.Group("/v1"), threads)
	return engine
}

func Serve(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	return ServeAs(t, engine, method, path, "application/json", strings.NewReader(body))
}

func Get(
	t *testing.T,
	engine *gin.Engine,
	path string,
) *httptest.ResponseRecorder {
	t.Helper()
	return ServeAs(t, engine, http.MethodGet, path, "application/json", nil)
}

func ServeAs(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
	contentType string,
	body io.Reader,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1/spaces/"+SpaceID+"/threads"+path, body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

package icon_test

import (
	"cmp"
	"context"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/icon"
	"github.com/char2cs/crowbar/api/internal/api/route/resource/space/internal/picture"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/space"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

const crowbarHome = "/home/test/.crowbar"

type world struct {
	spaces     []domainspace.Space
	operations []domainoperation.Operation
	creates    int
	deleteErr  error
	snapshot   error
	leavesNone bool
}

func (w *world) List(
	_ context.Context,
) (
	[]domainspace.Space,
	error,
) {
	return append([]domainspace.Space(nil), w.spaces...), nil
}

func (w *world) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	at := w.indexOf(id)
	if at < 0 {
		return domainspace.Space{}, problem.ErrNotFound
	}
	return w.spaces[at], nil
}

func (w *world) Create(
	_ context.Context,
	id string,
	name string,
	root string,
	theme string,
) (
	created domainspace.Space,
	err error,
) {
	w.creates++
	created = domainspace.Space{ID: id, Name: name, Root: root, Order: len(w.spaces), Theme: theme}
	w.spaces = append(w.spaces, created)
	return created, nil
}

func (w *world) Rename(
	_ context.Context,
	id string,
	name string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Name = name })
}

func (w *world) SetTheme(
	_ context.Context,
	id string,
	theme string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Theme = theme })
}

func (w *world) OfferTheme(
	_ context.Context,
	id string,
	theme string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Theme = cmp.Or(held.Theme, theme) })
}

func (w *world) Reorder(
	_ context.Context,
	id string,
	order int,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Order = order })
}

func (w *world) SetImage(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) {
		held.Icon = domainspace.Icon{HasImage: true, ImageVersion: held.Icon.ImageVersion + 1}
	})
}

func (w *world) SetEmoji(
	_ context.Context,
	id string,
	emoji string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Icon = domainspace.Icon{Emoji: emoji} })
}

func (w *world) ClearIcon(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	return w.edit(id, func(held *domainspace.Space) { held.Icon = domainspace.Icon{} })
}

func (w *world) Delete(
	_ context.Context,
	id string,
) error {
	if w.deleteErr != nil {
		return w.deleteErr
	}
	if w.leavesNone {
		return nil
	}
	w.operations = append(w.operations, domainoperation.Operation{
		ID:        "op-" + id,
		Kind:      "space.delete",
		Space:     id,
		State:     domainoperation.Succeeded,
		CreatedAt: time.Unix(int64(len(w.operations)+1), 0),
	})
	return nil
}

func (w *world) Snapshot(
	_ context.Context,
) (
	[]domainoperation.Operation,
	error,
) {
	return append([]domainoperation.Operation(nil), w.operations...), w.snapshot
}

func (w *world) Stat(
	_ string,
) (
	fs.FileInfo,
	error,
) {
	return nil, nil
}

func (w *world) Resolve(
	path string,
) (
	resolved string,
	err error,
) {
	return path, nil
}

func (w *world) edit(
	id string,
	change func(held *domainspace.Space),
) (
	domainspace.Space,
	error,
) {
	at := w.indexOf(id)
	if at < 0 {
		return domainspace.Space{}, problem.ErrNotFound
	}
	change(&w.spaces[at])
	return w.spaces[at], nil
}

func (w *world) indexOf(
	id string,
) int {
	for at, held := range w.spaces {
		if held.ID == id {
			return at
		}
	}
	return -1
}

type pictures struct {
	uploadOK bool
	validOK  bool
	storeErr error
	notEmoji bool
	stored   map[string][]byte
	removed  []string
	served   []string
}

func newPictures() *pictures {
	return &pictures{uploadOK: true, validOK: true, stored: map[string][]byte{}}
}

func (p *pictures) Serve(
	c *gin.Context,
	path string,
) {
	p.served = append(p.served, path)
	c.String(http.StatusOK, "image")
}

func (p *pictures) Remove(
	_ context.Context,
	path string,
) {
	p.removed = append(p.removed, path)
}

func (p *pictures) ReadUpload(
	c *gin.Context,
) (
	[]byte,
	bool,
) {
	if !p.uploadOK {
		c.Status(http.StatusBadRequest)
		return nil, false
	}
	return []byte("png-bytes"), true
}

func (p *pictures) Validate(
	c *gin.Context,
	_ []byte,
) bool {
	if !p.validOK {
		c.Status(http.StatusBadRequest)
	}
	return p.validOK
}

func (p *pictures) Store(
	path string,
	data []byte,
) error {
	if p.storeErr != nil {
		return p.storeErr
	}
	p.stored[path] = data
	return nil
}

func (p *pictures) IsSingleEmoji(
	_ string,
) bool {
	return !p.notEmoji
}

type fixture struct {
	engine   *gin.Engine
	world    *world
	pictures *pictures
}

func newFixture(
	t *testing.T,
	spaces ...domainspace.Space,
) *fixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := &world{spaces: spaces}
	pics := newPictures()
	cases := usecase.New(w, w, w, w, w, w, w)
	engine := gin.New()
	engine.Use(idempotency.New(newMemoryStore(), singleClient).Handler())
	icon.Register(
		engine.Group("/v1"),
		cases.Reader, cases.Icons,
		picture.Library{Files: pics, Uploads: pics, Emojis: pics, Home: crowbarHome},
	)
	return &fixture{engine: engine, world: w, pictures: pics}
}

func singleClient(
	_ context.Context,
) (
	string,
	bool,
) {
	return "client-1", true
}

func seeded(
	ids ...string,
) (
	spaces []domainspace.Space,
) {
	for at, id := range ids {
		spaces = append(spaces, domainspace.Space{ID: id, Name: id, Root: "/" + id, Order: at})
	}
	return spaces
}

func (f *fixture) serve(
	t *testing.T,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	return f.serveWith(t, method, path, body, nil)
}

func (f *fixture) serveWith(
	t *testing.T,
	method string,
	path string,
	body string,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	rec := httptest.NewRecorder()
	f.engine.ServeHTTP(rec, req)
	return rec
}

type memoryStore struct {
	mu      sync.Mutex
	results map[string][]byte
	started map[string]bool
}

func newMemoryStore() *memoryStore {
	return &memoryStore{results: map[string][]byte{}, started: map[string]bool{}}
}

func (m *memoryStore) Reserve(
	_ context.Context,
	client string,
	key string,
) (
	idempotency.Outcome,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	scope := client + "/" + key
	if result, done := m.results[scope]; done {
		return idempotency.Outcome{State: idempotency.Completed, Result: result}, nil
	}
	if m.started[scope] {
		return idempotency.Outcome{State: idempotency.Pending}, nil
	}
	m.started[scope] = true
	return idempotency.Outcome{State: idempotency.Reserved}, nil
}

func (m *memoryStore) Complete(
	_ context.Context,
	client string,
	key string,
	result []byte,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.results[client+"/"+key] = result
	return nil
}

func TestServeIconAnswers(t *testing.T) {
	spaces := []domainspace.Space{
		{ID: "pic", Icon: domainspace.Icon{HasImage: true, ImageVersion: 1}},
		{ID: "plain"},
	}
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantServed []string
	}{
		{name: "space with an image", path: "/spaces/pic/icon", wantStatus: http.StatusOK, wantServed: []string{crowbarHome + "/projects/pic/icon"}},
		{name: "space without an image", path: "/spaces/plain/icon", wantStatus: http.StatusNotFound},
		{name: "unknown space", path: "/spaces/nope/icon", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, spaces...)

			rec := f.serve(t, http.MethodGet, tt.path, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantServed, f.pictures.served)
		})
	}
}

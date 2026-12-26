package idempotency_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
)

const (
	routePath = "/v1/things"
	keyOne    = "key-1"
	clientA   = "client-a"
	clientB   = "client-b"
)

type callerKey struct{}

type entry struct {
	done   bool
	result []byte
}

type scope struct {
	client string
	key    string
}

type memoryStore struct {
	mu          sync.Mutex
	entries     map[scope]*entry
	reserveErr  error
	completeErr error
}

func newMemoryStore() *memoryStore {
	return &memoryStore{entries: make(map[scope]*entry)}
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
	if m.reserveErr != nil {
		return idempotency.Outcome{}, m.reserveErr
	}
	held, found := m.entries[scope{client, key}]
	if !found {
		m.entries[scope{client, key}] = &entry{}
		return idempotency.Outcome{State: idempotency.Reserved}, nil
	}
	if held.done {
		return idempotency.Outcome{State: idempotency.Completed, Result: held.result}, nil
	}
	return idempotency.Outcome{State: idempotency.Pending}, nil
}

func (m *memoryStore) Complete(
	_ context.Context,
	client string,
	key string,
	result []byte,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.completeErr != nil {
		return m.completeErr
	}
	held := m.entries[scope{client, key}]
	held.done = true
	held.result = result
	return nil
}

func (m *memoryStore) seed(
	client string,
	key string,
	held *entry,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries[scope{client, key}] = held
}

type rig struct {
	engine  *gin.Engine
	store   *memoryStore
	mu      sync.Mutex
	calls   int
	arrived chan struct{}
	hold    chan struct{}
}

func newRig() (r *rig) {
	gin.SetMode(gin.TestMode)
	r = &rig{store: newMemoryStore(), arrived: make(chan struct{}, 16)}
	r.engine = gin.New()
	r.engine.Use(idempotency.New(r.store, r.caller).Handler())
	r.engine.Any(routePath, r.handle)
	return r
}

func (r *rig) caller(
	ctx context.Context,
) (
	client string,
	ok bool,
) {
	r.arrived <- struct{}{}
	client, ok = ctx.Value(callerKey{}).(string)
	return client, ok && client != ""
}

func (r *rig) handle(
	c *gin.Context,
) {
	r.mu.Lock()
	r.calls++
	n := r.calls
	r.mu.Unlock()
	if r.hold != nil {
		<-r.hold
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"n": n, "echo": string(body)})
}

func (r *rig) handlerCalls() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls
}

func (r *rig) do(
	method string,
	key string,
	client string,
	body string,
) *httptest.ResponseRecorder {
	ctx := context.WithValue(context.Background(), callerKey{}, client)
	req := httptest.NewRequestWithContext(ctx, method, routePath, strings.NewReader(body))
	if key != "" {
		req.Header.Set(idempotency.Header, key)
	}
	rec := httptest.NewRecorder()
	r.engine.ServeHTTP(rec, req)
	return rec
}

func TestReplayWithinScope(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		keys      [2]string
		clients   [2]string
		bodies    [2]string
		calls     int
		sameReply bool
	}{
		{"post repeat replays", http.MethodPost, [2]string{keyOne, keyOne}, [2]string{clientA, clientA}, [2]string{"a", "a"}, 1, true},
		{"patch repeat replays", http.MethodPatch, [2]string{keyOne, keyOne}, [2]string{clientA, clientA}, [2]string{"a", "a"}, 1, true},
		{"delete repeat replays", http.MethodDelete, [2]string{keyOne, keyOne}, [2]string{clientA, clientA}, [2]string{"a", "a"}, 1, true},
		{"other client is another entry", http.MethodPost, [2]string{keyOne, keyOne}, [2]string{clientA, clientB}, [2]string{"a", "a"}, 2, false},
		{"other key is another entry", http.MethodPost, [2]string{keyOne, "key-2"}, [2]string{clientA, clientA}, [2]string{"a", "a"}, 2, false},
		{"different body replays first result", http.MethodPost, [2]string{keyOne, keyOne}, [2]string{clientA, clientA}, [2]string{"first", "second"}, 1, true},
		{"local socket repeat replays", http.MethodPost, [2]string{keyOne, keyOne}, [2]string{"", ""}, [2]string{"a", "a"}, 1, true},
		{"no key always runs", http.MethodPost, [2]string{"", ""}, [2]string{clientA, clientA}, [2]string{"a", "a"}, 2, false},
		{"get is never recorded", http.MethodGet, [2]string{keyOne, keyOne}, [2]string{clientA, clientA}, [2]string{"a", "a"}, 2, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()

			first := r.do(tt.method, tt.keys[0], tt.clients[0], tt.bodies[0])
			second := r.do(tt.method, tt.keys[1], tt.clients[1], tt.bodies[1])

			assert.Equal(t, tt.calls, r.handlerCalls())
			assert.Equal(t, tt.sameReply, first.Body.String() == second.Body.String())
			assert.Equal(t, http.StatusCreated, second.Code)
		})
	}
}

func TestReplayKeepsContentType(t *testing.T) {
	r := newRig()
	first := r.do(http.MethodPost, keyOne, clientA, "a")

	second := r.do(http.MethodPost, keyOne, clientA, "a")

	assert.Equal(t, first.Header().Get("Content-Type"), second.Header().Get("Content-Type"))
	assert.Equal(t, first.Body.String(), second.Body.String())
}

func TestRejections(t *testing.T) {
	tests := []struct {
		name    string
		arrange func(*memoryStore)
		status  int
	}{
		{"reserve fails", func(s *memoryStore) { s.reserveErr = errors.New("disk") }, http.StatusInternalServerError},
		{
			"stored response unreadable",
			func(s *memoryStore) { s.seed(clientA, keyOne, &entry{done: true, result: []byte("not json")}) },
			http.StatusInternalServerError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			tt.arrange(r.store)

			rec := r.do(http.MethodPost, keyOne, clientA, "a")

			assert.Equal(t, tt.status, rec.Code)
			assert.Zero(t, r.handlerCalls())
		})
	}
}

func TestAReservationLeftByAnEngineThatDiedRunsAgainAndIsStored(t *testing.T) {
	r := newRig()
	r.store.seed(clientA, keyOne, &entry{})

	first := r.do(http.MethodPost, keyOne, clientA, "a")
	second := r.do(http.MethodPost, keyOne, clientA, "a")

	assert.Equal(t, http.StatusCreated, first.Code)
	assert.Equal(t, first.Body.String(), second.Body.String())
	assert.Equal(t, 1, r.handlerCalls())
}

func TestCompleteFailureStillAnswers(t *testing.T) {
	r := newRig()
	r.store.completeErr = errors.New("disk")

	rec := r.do(http.MethodPost, keyOne, clientA, "a")

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, 1, r.handlerCalls())
}

func TestConcurrentSameKeyRunsOnce(t *testing.T) {
	r := newRig()
	r.hold = make(chan struct{})
	replies := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { replies <- r.do(http.MethodPost, keyOne, clientA, "a") }()
	}
	<-r.arrived
	<-r.arrived
	close(r.hold)

	first, second := <-replies, <-replies

	require.Equal(t, 1, r.handlerCalls())
	assert.Equal(t, first.Body.String(), second.Body.String())
	assert.Equal(t, http.StatusCreated, second.Code)
}

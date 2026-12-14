package testutil

import (
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"
)

const frameBuffer = 16

type FakeWS struct {
	Frames   chan []byte
	Accepted chan struct{}

	t       *testing.T
	srv     *httptest.Server
	mu      sync.Mutex
	tickets map[string]bool
	conn    *websocket.Conn
	closing chan struct{}
}

func NewFakeWS(
	t *testing.T,
	protocols ...string,
) (f *FakeWS) {
	t.Helper()
	f = &FakeWS{
		t:        t,
		Frames:   make(chan []byte, frameBuffer),
		Accepted: make(chan struct{}, frameBuffer),
		tickets:  map[string]bool{},
		closing:  make(chan struct{}),
	}
	up := websocket.Upgrader{Subprotocols: protocols}
	f.srv = httptest.NewServer(f.accept(up))
	t.Cleanup(func() {
		close(f.closing)
		f.Drop()
		f.srv.Close()
	})
	return f
}

func (f *FakeWS) accept(
	up websocket.Upgrader,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if !f.redeem(r) {
			http.Error(w, "ticket rejected", http.StatusUnauthorized)
			return
		}
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		f.mu.Lock()
		f.conn = conn
		f.mu.Unlock()
		f.Accepted <- struct{}{}
		f.pump(conn)
	}
}

func (f *FakeWS) NewTicket() (ticket string) {
	ticket = rand.Text()
	f.mu.Lock()
	f.tickets[ticket] = false
	f.mu.Unlock()
	return ticket
}

func (f *FakeWS) URL(
	ticket string,
) string {
	return "ws" + strings.TrimPrefix(f.srv.URL, "http") + "/?ticket=" + ticket
}

func (f *FakeWS) Send(
	msg []byte,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.conn == nil {
		return websocket.ErrCloseSent
	}
	return f.conn.WriteMessage(websocket.TextMessage, msg)
}

func (f *FakeWS) Drop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.conn != nil {
		if err := f.conn.UnderlyingConn().Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			f.t.Logf("testutil: drop websocket: %v", err)
		}
	}
}

func (f *FakeWS) redeem(
	r *http.Request,
) bool {
	ticket := r.URL.Query().Get("ticket")
	if ticket == "" {
		ticket = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	used, known := f.tickets[ticket]
	if !known || used {
		return false
	}
	f.tickets[ticket] = true
	return true
}

func (f *FakeWS) pump(
	conn *websocket.Conn,
) {
	for {
		kind, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if kind != websocket.TextMessage {
			continue
		}
		select {
		case f.Frames <- msg:
		case <-f.closing:
			return
		}
	}
}

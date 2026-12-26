package stubserver

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"syscall"

	"github.com/gorilla/websocket"
)

type Server struct {
	Mu       sync.Mutex
	Address  string
	Refuse   bool
	Envelope bool
	Routes   []string
	Report   func(format string, args ...any)
}

func (s *Server) Route(
	path string,
) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Routes = append(s.Routes, path)
}

func (s *Server) Pairings() []string {
	return slices.DeleteFunc(s.Seen(), func(route string) bool { return route != "pair" })
}

func (s *Server) Seen() []string {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	return append([]string(nil), s.Routes...)
}

func (s *Server) ExtensionRoutes() []string {
	return slices.DeleteFunc(s.Seen(), func(route string) bool {
		return !slices.ContainsFunc(ExtensionRoutePrefixes(), func(prefix string) bool {
			return strings.HasPrefix(route, prefix)
		})
	})
}

func (s *Server) Check(
	err error,
) {
	closed := websocket.IsCloseError(err, websocket.CloseAbnormalClosure, websocket.CloseGoingAway) ||
		errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, net.ErrClosed)
	if err != nil && !closed {
		s.Report("stub server: %v", err)
	}
}

func (s *Server) Reply(
	w http.ResponseWriter,
	body string,
) {
	_, err := w.Write([]byte(body))
	s.Check(err)
}

func (s *Server) ServePair(
	w http.ResponseWriter,
	_ *http.Request,
) {
	s.Route("pair")
	s.Mu.Lock()
	refused := s.Refuse
	s.Mu.Unlock()
	if refused {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	s.Reply(w, `{"data":{"token":"tok","clientId":"cid"}}`)
}

func (s *Server) ServeExtension(
	w http.ResponseWriter,
	req *http.Request,
) {
	s.Route(req.PathValue("verb") + ":" + req.PathValue("id"))
	if req.PathValue("id") == "broken" {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	s.Reply(w, `{"data":{}}`)
}

func (s *Server) ServePermissions(
	w http.ResponseWriter,
	_ *http.Request,
) {
	s.Reply(w, `{"data":[{"extension":"workflow","capability":"mcp","state":"needs-approval"},{"extension":"workflow","capability":"secret","state":"approved"},{"extension":"forge","capability":"mcp","state":"needs-approval"}]}`)
}

func (s *Server) ServeApproval(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	s.Check(json.NewDecoder(req.Body).Decode(&body))
	s.Route(RouteApprove + body["extension"] + ":" + body["grant"])
	s.Reply(w, `{"data":{}}`)
}

func (s *Server) ServeSpace(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	s.Check(json.NewDecoder(req.Body).Decode(&body))
	s.Route("space:" + body["name"] + "=" + body["path"])
	if s.Envelope {
		s.Reply(w, `{"data":{"operation":{"projectId":"id-`+body["name"]+`"}}}`)
		return
	}
	s.Reply(w, `{"data":{"id":"id-`+body["name"]+`","name":"`+body["name"]+`","root":"`+body["path"]+`"}}`)
}

func (s *Server) ServeThread(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	s.Check(json.NewDecoder(req.Body).Decode(&body))
	s.Route("thread:" + req.PathValue("space") + ":" + body["provider"] + ":" + body["id"])
	s.Reply(w, `{"data":{"id":"`+body["id"]+`"}}`)
}

func (s *Server) ServeStream(
	w http.ResponseWriter,
	req *http.Request,
) {
	upgrader := websocket.Upgrader{}
	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	defer func() { s.Check(conn.Close()) }()
	s.Check(conn.WriteJSON(map[string]string{"event": "ready"}))
	if s.Envelope {
		s.Check(conn.WriteJSON(map[string]string{"t": "entity", "kind": "project"}))
	}
	s.Drain(conn)
}

func (s *Server) Drain(
	conn *websocket.Conn,
) {
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return
		}
		s.Route("stream:" + string(message))
	}
}

func (s *Server) Serve() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /pair", s.ServePair)
	mux.HandleFunc("POST /spaces", s.ServeSpace)
	mux.HandleFunc("POST /spaces/{space}/threads", s.ServeThread)
	mux.HandleFunc("POST /ext/{id}/{verb}", s.ServeExtension)
	mux.HandleFunc("GET /permissions", s.ServePermissions)
	mux.HandleFunc("POST /permissions", s.ServeApproval)
	mux.HandleFunc("GET /stream", s.ServeStream)
	return mux
}

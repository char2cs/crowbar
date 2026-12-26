package browser

import (
	"github.com/gorilla/websocket"

	browseraccess "github.com/char2cs/crowbar/api/internal/app/access/browser"
)

const (
	helloFrame = `{"type":"hello"}`
	readLimit  = 16 << 20
)

func runPeer(
	conn *websocket.Conn,
	access browseraccess.Access,
	alive keepalive,
) {
	conn.SetReadLimit(readLimit)
	alive.arm(conn)
	stop := make(chan struct{})
	defer close(stop)
	go alive.pings(conn, stop)

	p := &peer{conn: conn}
	session := access.Attach(p)
	defer session.Close()
	if p.Send([]byte(helloFrame)) != nil {
		return
	}
	readPeerFrames(conn, alive, session.Receive)
}

func readPeerFrames(
	conn *websocket.Conn,
	alive keepalive,
	receive func(frame []byte),
) {
	for {
		kind, frame, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if alive.extend(conn) != nil {
			return
		}
		if kind == websocket.TextMessage {
			receive(frame)
		}
	}
}

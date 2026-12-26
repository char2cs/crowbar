package frame

type Hub struct {
	clients map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[*Client]struct{})}
}

func (h *Hub) Len() int {
	return len(h.clients)
}

func (h *Hub) Add(
	c *Client,
) {
	h.clients[c] = struct{}{}
}

func (h *Hub) Detach(
	ch <-chan Output,
) {
	for c := range h.clients {
		if ch == c.Frames() {
			delete(h.clients, c)
			close(c.send)
			return
		}
	}
}

func (h *Hub) Broadcast(
	frame Output,
) {
	var overflow []*Client
	for c := range h.clients {
		select {
		case c.send <- frame:
		default:
			overflow = append(overflow, c)
		}
	}
	for _, c := range overflow {
		delete(h.clients, c)
		close(c.send)
	}
}

func (h *Hub) CloseAll() {
	for c := range h.clients {
		close(c.send)
	}
	h.clients = make(map[*Client]struct{})
}

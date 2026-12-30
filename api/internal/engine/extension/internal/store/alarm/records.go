package alarm

import portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"

type Records interface {
	portstore.Keyed[Record, string]
	portstore.Lister[Record, string]
}

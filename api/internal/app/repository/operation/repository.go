package operation

import "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"

type Repository struct {
	rows  store.Operations
	clock Clock
}

package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Service interface {
	Events() map[string]route.EventFunc
	Reconcile(space string) error
	ReconcileRepo(
		space string,
		key string,
	) error
	Refresh(
		space string,
		key string,
	) error
}

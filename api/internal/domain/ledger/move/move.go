package move

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	Requested = "requested"
	Applying  = "applying"
	Done      = "done"
	Failed    = "failed"
	Cancelled = "cancelled"
)

type Move struct {
	Phase         string   `json:"phase"`
	RequestID     string   `json:"requestId"`
	To            string   `json:"to,omitempty"`
	ToKey         string   `json:"toKey,omitempty"`
	ParentID      string   `json:"parentId,omitempty"`
	Order         *int     `json:"order,omitempty"`
	Following     []string `json:"following,omitempty"`
	With          string   `json:"with,omitempty"`
	Label         string   `json:"label,omitempty"`
	By            string   `json:"by,omitempty"`
	From          string   `json:"from,omitempty"`
	FromDir       string   `json:"fromDir,omitempty"`
	FromFolder    string   `json:"fromFolder,omitempty"`
	FromParentID  string   `json:"fromParentId,omitempty"`
	FromOrder     *int     `json:"fromOrder,omitempty"`
	ToDir         string   `json:"toDir,omitempty"`
	Note          string   `json:"note,omitempty"`
	Prepare       string   `json:"prepare,omitempty"`
	PrepareOrigin string   `json:"prepareOrigin,omitempty"`
	PrepareValues string   `json:"prepareValues,omitempty"`
	Owner         string   `json:"owner,omitempty"`
	Parked        bool     `json:"parked,omitempty"`
	Reason        string   `json:"reason,omitempty"`
}

func (m Move) Open() bool {
	return m.Phase == Requested || m.Phase == Applying
}

func (m Move) IsByUser() bool {
	return m.By == event.OriginKindUser
}

func (m Move) Placement() (
	placement folder.Placement,
) {
	placement = folder.Placement{Folder: m.To, Order: folder.NoPosition}
	if m.ParentID != m.To {
		placement.ParentThread = thread.ID(m.ParentID)
	}
	if m.Order != nil {
		placement.Order = *m.Order
	}
	return placement
}

func (m Move) Drop() folder.Drop {
	return folder.Drop{At: m.Placement(), Following: m.Following}
}

func knownPhase(phase string) bool {
	return slices.Contains([]string{Requested, Applying, Done, Failed, Cancelled}, phase)
}

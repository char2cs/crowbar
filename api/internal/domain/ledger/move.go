package ledger

type Move struct {
	Phase         string `json:"phase"`
	RequestID     string `json:"requestId"`
	To            string `json:"to,omitempty"`
	ToKey         string `json:"toKey,omitempty"`
	ParentID      string `json:"parentId,omitempty"`
	Order         *int   `json:"order,omitempty"`
	Label         string `json:"label,omitempty"`
	By            string `json:"by,omitempty"`
	From          string `json:"from,omitempty"`
	FromDir       string `json:"fromDir,omitempty"`
	ToDir         string `json:"toDir,omitempty"`
	Note          string `json:"note,omitempty"`
	Prepare       string `json:"prepare,omitempty"`
	PrepareOrigin string `json:"prepareOrigin,omitempty"`
	PrepareValues string `json:"prepareValues,omitempty"`
	Owner         string `json:"owner,omitempty"`
	Parked        bool   `json:"parked,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

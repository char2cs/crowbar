package placementsfix

type ChatDoc struct {
	ID        string `json:"id"`
	Workspace string `json:"workspaceId"`
	ParentID  string `json:"parentId,omitempty"`
	Order     int    `json:"order"`
	Working   bool   `json:"working"`
	Ledger    int    `json:"ledgerCursor"`
}

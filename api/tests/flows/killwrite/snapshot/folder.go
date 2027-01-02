package snapshot

type Folder struct {
	ID       string `json:"id"`
	Parent   string `json:"parentId"`
	Owner    string `json:"owner"`
	OwnerKey string `json:"ownerKey"`
	Detached bool   `json:"detached"`
	State    struct {
		Kind string `json:"kind"`
	} `json:"state"`
}

func (f Folder) ownerKey() string {
	if f.OwnerKey == "" || f.Detached {
		return ""
	}
	return f.Owner + "/" + f.OwnerKey
}

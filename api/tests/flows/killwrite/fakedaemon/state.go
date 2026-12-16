package fakedaemon

import ()

type daemonFolder struct {
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	OwnerKey string `json:"ownerKey"`
	Detached bool   `json:"detached"`
	State    struct {
		Kind string `json:"kind"`
	} `json:"state"`
}

type daemonThread struct {
	Thread string `json:"thread"`
	Folder string `json:"folderId"`
}

type daemonRecord struct {
	ID    string `json:"id"`
	Phase string `json:"phase"`
}

type daemonSpace struct {
	ID      string         `json:"id"`
	Folders []daemonFolder `json:"folders"`
	Threads []daemonThread `json:"threads"`
	Records []daemonRecord `json:"records"`
}

type daemonExtension struct {
	ID      string `json:"id"`
	Desired string `json:"desired"`
	Version string `json:"version"`
}

type daemonState struct {
	Spaces     []*daemonSpace    `json:"spaces"`
	Extensions []daemonExtension `json:"extensions"`
	Serial     int               `json:"serial"`
}

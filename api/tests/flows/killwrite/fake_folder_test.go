package killwrite_test

type fakeFolder struct {
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	OwnerKey string `json:"ownerKey"`
	Detached bool   `json:"detached"`
	State    struct {
		Kind string `json:"kind"`
	} `json:"state"`
}

func extensionFolder(
	extension string,
	space string,
) fakeFolder {
	return fakeFolder{ID: extension + "-" + space, Owner: extension, OwnerKey: space}
}

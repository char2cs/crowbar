package world

type FakeFolder struct {
	ID       string `json:"id"`
	Owner    string `json:"owner"`
	OwnerKey string `json:"ownerKey"`
	Detached bool   `json:"detached"`
	State    struct {
		Kind string `json:"kind"`
	} `json:"state"`
}

func ExtensionFolder(
	extension string,
	space string,
) FakeFolder {
	return FakeFolder{ID: extension + "-" + space, Owner: extension, OwnerKey: space}
}

package listing

type Snapshot struct {
	Space   string
	Rev     int64
	Offsets Offsets
	Folders []Folder
	Threads []Thread
}

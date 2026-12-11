package structure

type ReadSnapshot struct {
	Space   string
	Rev     int64
	Offsets ReadOffsets
	Folders []ReadFolder
	Threads []ReadThread
}

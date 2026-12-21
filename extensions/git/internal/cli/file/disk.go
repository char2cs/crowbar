package file

type Disk interface {
	Stat(path string) (entry Entry, err error)
	Remove(path string) error
}

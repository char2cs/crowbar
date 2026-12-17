package migrate

type FreeBytesFunc func(path string) (uint64, error)

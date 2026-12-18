package disk

type FreeBytesFunc func(path string) (uint64, error)

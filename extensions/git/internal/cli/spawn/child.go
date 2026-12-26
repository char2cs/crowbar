package spawn

type Child interface {
	Read() (chunk Chunk, found bool, err error)
	Wait() (exit int32, err error)
	Kill()
}

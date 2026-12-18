package conn

type Driver interface {
	Close() error
}

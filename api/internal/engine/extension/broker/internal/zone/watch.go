package zone

type watch interface {
	Wait() (err error)
	Close() (err error)
}

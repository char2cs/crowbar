package incoming

type Incoming interface {
	Request(
		request UninstallRequest,
	) error

	Files() (
		paths []string,
		err error,
	)

	Discard(
		path string,
	) error

	Quarantine(
		path string,
	) error

	Sweep() error

	Folder() (
		dir string,
		err error,
	)
}

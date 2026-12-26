package exposure

const (
	portInUseText = "That port is already in use. Pick another."
	ErrPortInUse  = PortInUseError(portInUseText)
)

type PortInUseError string

func (e PortInUseError) Error() string {
	return string(e)
}

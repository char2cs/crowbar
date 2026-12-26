package thread

type Side string

const (
	SideLeft  Side = "left"
	SideRight Side = "right"
)

func (s Side) Other() Side {
	if s == SideLeft {
		return SideRight
	}
	return SideLeft
}

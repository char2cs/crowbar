package tool

type Side string

const (
	SideLeft  Side = "left"
	SideRight Side = "right"
)

func (s Side) other() Side {
	if s == SideLeft {
		return SideRight
	}
	return SideLeft
}

package witbind

const (
	genMethodWire      = "[method]%s.%s"
	genStaticWire      = "[static]%s.%s"
	genConstructorWire = "[constructor]%s"
)

type genFunc struct {
	Func     *WitFunc
	Wire     string
	Resource *WitType
	Go       string
}

package catalogue

type View struct {
	Revision   uint64          `json:"revision"`
	Interfaces []InterfaceView `json:"interfaces"`
}

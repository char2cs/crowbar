package chrome

type ModalEntry struct {
	Name   string       `json:"name"`
	Fields []FieldEntry `json:"fields"`
}

package record

type List[T any] struct {
	Items    []T  `json:"items"`
	Complete bool `json:"complete"`
}

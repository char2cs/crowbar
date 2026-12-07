package fault

type clockRequest struct {
	ID     uint64 `json:"id"`
	Op     string `json:"op"`
	Millis int64  `json:"millis"`
}

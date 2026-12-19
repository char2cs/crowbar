package request

type Path struct {
	Path string `json:"path" binding:"required"`
}

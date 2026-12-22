package creation

type createBody struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ParentID string `json:"parentId"`
	Order    *int   `json:"order"`
}

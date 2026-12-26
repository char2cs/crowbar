package editing

type patchBody struct {
	Name     *string `json:"name"`
	ParentID *string `json:"parentId"`
	Order    *int    `json:"order"`
}

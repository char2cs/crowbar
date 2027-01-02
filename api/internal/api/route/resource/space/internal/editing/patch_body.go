package editing

type patchBody struct {
	Order        *int    `json:"order"`
	Name         *string `json:"name"`
	Theme        *string `json:"theme"`
	OfferedTheme *string `json:"offeredTheme"`
}

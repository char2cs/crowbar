package shape

type Posted struct {
	ID      int64  `json:"id"`
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	Sha     string `json:"sha"`
}

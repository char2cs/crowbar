package shape

type Ref struct {
	Ref  string      `json:"ref"`
	Sha  string      `json:"sha"`
	Repo *Repository `json:"repo"`
}

package plan

const (
	Replace = "replace"
	Upsert  = "upsert"
)

type Plan struct {
	Op    string `json:"op"`
	Items []Item `json:"items"`
}

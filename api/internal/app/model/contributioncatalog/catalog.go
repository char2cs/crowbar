package contributioncatalog

type Catalog struct {
	Cursor     uint64      `json:"cursor"`
	Extensions []Extension `json:"extensions"`
}

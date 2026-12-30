package turn

type Owed struct {
	Owed  bool   `json:"owed"`
	Cause string `json:"cause,omitempty"`
}

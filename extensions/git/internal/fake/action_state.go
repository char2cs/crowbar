package fake

type ActionState struct {
	ID      string
	Enabled bool
	Checked *bool
	Label   *string
	Tooltip *string
	Params  []Pair
}

package transcript

type AskResolved struct {
	AskID      string   `json:"askId"`
	Resolution string   `json:"resolution"`
	OptionIDs  []string `json:"optionIds,omitempty"`
}

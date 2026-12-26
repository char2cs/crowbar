package ask

const (
	ResolutionAnswered  = "answered"
	ResolutionProceeded = "proceeded"
	ResolutionRefused   = "refused"
	ResolutionAbandoned = "abandoned"
)

type Resolved struct {
	AskID      string   `json:"askId"`
	Resolution string   `json:"resolution"`
	OptionIDs  []string `json:"optionIds,omitempty"`
}

package pair

type mintCodeResponse struct {
	Code              string   `json:"code"`
	ServerFingerprint string   `json:"serverFingerprint"`
	Addresses         []string `json:"addresses"`
	Picture           []string `json:"picture"`
}

package exposure

import (
	coreexposure "github.com/char2cs/crowbar/api/internal/core/exposure"
)

type accessResponse struct {
	Enabled     bool     `json:"enabled"`
	Address     string   `json:"address"`
	Reachable   []string `json:"reachable"`
	Fingerprint string   `json:"fingerprint"`
	Error       string   `json:"error,omitempty"`
}

func respond(
	st coreexposure.Status,
) (resp accessResponse) {
	resp = accessResponse{
		Enabled:     st.Enabled,
		Address:     st.Address,
		Reachable:   st.Reachable,
		Fingerprint: st.Fingerprint,
		Error:       st.Error,
	}
	if resp.Reachable == nil {
		resp.Reachable = []string{}
	}
	return resp
}

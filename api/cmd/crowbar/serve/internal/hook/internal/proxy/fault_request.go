//go:build testhooks

package proxy

type faultRequest struct {
	Op     string `json:"op"`
	Status int    `json:"status"`
	Times  int    `json:"times"`
}

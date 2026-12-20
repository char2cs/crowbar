//go:build testhooks

package clock

type advanceRequest struct {
	Millis int64 `json:"millis"`
}

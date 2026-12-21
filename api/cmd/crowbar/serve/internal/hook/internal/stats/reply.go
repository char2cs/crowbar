//go:build testhooks

package stats

type statsReply struct {
	Goroutines    int `json:"goroutines"`
	ExpiredLeases int `json:"expiredLeases"`
}

//go:build testhooks

package probe

type statsReply struct {
	Goroutines    int `json:"goroutines"`
	ExpiredLeases int `json:"expiredLeases"`
}

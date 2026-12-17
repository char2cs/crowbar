//go:build testhooks

package main

type statsReply struct {
	Goroutines    int `json:"goroutines"`
	ExpiredLeases int `json:"expiredLeases"`
}

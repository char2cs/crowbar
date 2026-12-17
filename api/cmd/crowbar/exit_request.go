//go:build testhooks

package main

type exitRequest struct {
	Commit int64  `json:"commit"`
	Fact   string `json:"fact"`
	Disarm bool   `json:"disarm"`
}

package main

type exitRequest struct {
	Commit int64  `json:"commit"`
	Fact   string `json:"fact"`
}

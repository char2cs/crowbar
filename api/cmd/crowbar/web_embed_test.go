//go:build !noEmbed

package main

import "testing"

func TestEmbeddedWebHoldsDist(t *testing.T) {
	if _, err := embeddedWeb().Open("web/dist"); err != nil {
		t.Fatalf("open web/dist: %v", err)
	}
}

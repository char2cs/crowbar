//go:build noEmbed

package main

import "testing"

func TestEmbeddedWebHoldsNoAssets(t *testing.T) {
	if _, err := embeddedWeb().Open("web/dist"); err == nil {
		t.Fatal("expected the no-embed build to hold no web assets")
	}
}

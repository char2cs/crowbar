package guest_test

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type plainName string

func TestJSONMethodTypesRefused(t *testing.T) {
	_, err := guest.EncodeJSON(net.IPv4(1, 2, 3, 4))
	if !errors.Is(err, guest.ErrJSON) {
		t.Fatalf("EncodeJSON() error = %v; want ErrJSON", err)
	}
}

func TestJSONBuiltInTypesAccepted(t *testing.T) {
	for _, value := range []any{time.Unix(0, 0).UTC(), plainName("x"), "x"} {
		if _, err := guest.EncodeJSON(value); err != nil {
			t.Fatalf("EncodeJSON(%T) error = %v", value, err)
		}
	}
}

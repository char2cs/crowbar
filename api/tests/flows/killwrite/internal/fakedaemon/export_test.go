package fakedaemon

import (
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

const HealthOK = healthOK

func Routes(
	d *serving.Daemon,
) http.Handler {
	return routes(d)
}

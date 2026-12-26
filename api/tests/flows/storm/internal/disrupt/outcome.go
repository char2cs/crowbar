package disrupt

import (
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type Outcome struct {
	Answers []client.Response
	Kills   int
}

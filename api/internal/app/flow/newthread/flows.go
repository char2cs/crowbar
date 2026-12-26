package newthread

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/failure"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/launch"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/reprovisioning"
)

type Flows struct {
	Create      creation.Creator
	Start       launch.Starter
	Fail        failure.Failer
	Provision   provisioning.Provisioner
	Reprovision reprovisioning.Reprovisioner
}

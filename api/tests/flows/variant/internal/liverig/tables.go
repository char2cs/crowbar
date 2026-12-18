package liverig

import (
	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

func Tables() map[engine.APIVersion]binding.Table {
	table := binding.Table{
		refuse.ActionPairRedeem:        {Method: "POST", Path: "/pair"},
		refuse.ActionSpaceCreate:       {Method: "POST", Path: "/spaces"},
		refuse.ActionThreadCreate:      {Method: "POST", Path: "/spaces/{projectId}/threads"},
		refuse.ActionStreamOpen:        {Method: "GET", Path: "/stream"},
		refuse.ActionExtensionDisable:  {Method: "POST", Path: "/ext/{id}/disable"},
		refuse.ActionExtensionEnable:   {Method: "POST", Path: "/ext/{id}/enable"},
		refuse.ActionExtensionCrash:    {Method: "POST", Path: "/ext/{id}/crash"},
		refuse.ActionPermissionList:    {Method: "GET", Path: "/permissions"},
		refuse.ActionPermissionApprove: {Method: "POST", Path: "/permissions"},
	}
	return map[engine.APIVersion]binding.Table{engine.V1: table}
}

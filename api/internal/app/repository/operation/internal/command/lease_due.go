package command

import domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"

type leaseDue func(op domainoperation.Operation) bool

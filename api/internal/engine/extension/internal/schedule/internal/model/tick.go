package model

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Tick struct {
	Extension extension.ID
	Event     string
	Subject   Subject
}

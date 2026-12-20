package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/access"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/agent"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/migrate"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/query"
)

type Repository struct {
	*command.Writer
	*query.Reads
	Access    access.Access
	Agent     agent.Agent
	Extension extension.Extension
	Migration *migrate.Importer
}

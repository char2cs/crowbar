package migration

func workspaceTable() corpusReadTable {
	return corpusReadTable{
		name:    "read_workspaces",
		columns: "id, data",
		ddl:     []string{`CREATE TABLE read_workspaces (id text, data blob, PRIMARY KEY (id))`},
	}
}

func chatTable() corpusReadTable {
	return corpusReadTable{
		name:    "agent_chats_read",
		columns: "id, workspace_id, data",
		ddl: []string{
			`CREATE TABLE agent_chats_read (id text, workspace_id text, data blob, PRIMARY KEY (id))`,
			`CREATE INDEX idx_agent_chats_read_workspace_id ON agent_chats_read (workspace_id)`,
		},
	}
}

func reviewTable() corpusReadTable {
	return corpusReadTable{
		name:    "read_review_threads",
		columns: "id, data",
		ddl:     []string{`CREATE TABLE read_review_threads (id text, data blob, PRIMARY KEY (id))`},
	}
}

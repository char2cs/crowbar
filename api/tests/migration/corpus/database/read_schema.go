package database

func Workspaces() ReadTable {
	return ReadTable{
		Name:    "read_workspaces",
		Columns: "id, data",
		DDL:     []string{`CREATE TABLE read_workspaces (id text, data blob, PRIMARY KEY (id))`},
	}
}

func Chats() ReadTable {
	return ReadTable{
		Name:    "agent_chats_read",
		Columns: "id, workspace_id, data",
		DDL: []string{
			`CREATE TABLE agent_chats_read (id text, workspace_id text, data blob, PRIMARY KEY (id))`,
			`CREATE INDEX idx_agent_chats_read_workspace_id ON agent_chats_read (workspace_id)`,
		},
	}
}

func Reviews() ReadTable {
	return ReadTable{
		Name:    "read_review_threads",
		Columns: "id, data",
		DDL:     []string{`CREATE TABLE read_review_threads (id text, data blob, PRIMARY KEY (id))`},
	}
}

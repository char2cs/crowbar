package migration

const (
	RunnerDB   = "agent_runner.db"
	ActivityDB = "agent_activity.db"
)

const (
	ConversationsDDL = `CREATE TABLE agent_chat_conversations (
	chat_id TEXT, session_id TEXT, workspace_id TEXT, provider_id TEXT,
	first_seen_at DATETIME, last_active_at DATETIME,
	PRIMARY KEY (chat_id, session_id))`

	PlacementsDDL = `CREATE TABLE agent_chat_placements (
	chat_id TEXT, provider_id TEXT, workspace_id TEXT, last_placed_at DATETIME,
	PRIMARY KEY (chat_id, provider_id))`

	RunnersDDL = `CREATE TABLE agent_runners (
	id TEXT PRIMARY KEY, workspace_id TEXT, provider_id TEXT, terminal_session TEXT,
	current_chat_id TEXT, launch_model TEXT, launch_effort TEXT, reported_model TEXT,
	reported_effort TEXT, launch_permission_level TEXT, started_at DATETIME)`

	InterruptionsDDL = `CREATE TABLE agent_interruptions (
	key TEXT PRIMARY KEY, id TEXT, turn_id TEXT, chat_id TEXT, seq INTEGER,
	display_order INTEGER, kind TEXT, detail TEXT, at DATETIME, resolved_at DATETIME)`

	TurnsDDL = `CREATE TABLE agent_turns (
	key TEXT PRIMARY KEY, id TEXT, chat_id TEXT, seq INTEGER, display_order INTEGER,
	item_index INTEGER, role TEXT, provider_id TEXT, runner_id TEXT, session_id TEXT,
	text TEXT, effort TEXT, status TEXT, diff TEXT, plan TEXT, plan_updated_at DATETIME,
	started_at DATETIME, ended_at DATETIME)`

	ToolCallsDDL = `CREATE TABLE agent_tool_calls (
	key TEXT PRIMARY KEY, id TEXT, turn_id TEXT, chat_id TEXT, seq INTEGER, name TEXT,
	kind TEXT, locations TEXT, target TEXT, request_ref TEXT, result_ref TEXT, diff TEXT,
	status TEXT, error TEXT, duration_ms INTEGER, subagent_id TEXT,
	started_at DATETIME, ended_at DATETIME)`

	SubagentsDDL = `CREATE TABLE agent_subagents (
	key TEXT PRIMARY KEY, id TEXT, turn_id TEXT, chat_id TEXT, seq INTEGER,
	agent_type TEXT, started_at DATETIME, ended_at DATETIME, messages TEXT)`

	ChoicesDDL = `CREATE TABLE agent_choices (
	key TEXT PRIMARY KEY, id TEXT, turn_id TEXT, chat_id TEXT, seq INTEGER, kind TEXT,
	prompt_id TEXT, tool_id TEXT, tool_name TEXT, title TEXT, question TEXT, mode TEXT,
	multi NUMERIC, options TEXT, questions TEXT, schema TEXT, at DATETIME,
	resolved_at DATETIME, resolution TEXT, auto_approved NUMERIC, answered_option_ids TEXT)`
)

const PromptsDir = "prompt-requests"

const providerSwitched = "provider_switched"

use serde::Deserialize;

use crate::extensions::declaration::declared::surface::setting_decl::SettingDecl;
use crate::extensions::declaration::permissions::add_view::AddView;
use crate::extensions::declaration::views::placement::tool_view::ToolView;
use crate::extensions::declaration::views::settings_page::reported::agent_limit_view::AgentLimitView;
use crate::extensions::declaration::views::settings_page::reported::facts_view::FactsView;
use crate::extensions::declaration::views::settings_page::reported::status_line_view::StatusLineView;
use crate::extensions::declaration::views::settings_page::reported::stopped_job_view::StoppedJobView;
use crate::extensions::declaration::views::settings_page::staged_view::StagedView;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub(crate) struct RecordView {
    pub id: String,
    pub desired: Desired,
    pub state: RunState,
    #[serde(default)]
    pub reason: String,
    #[serde(default)]
    pub version: String,
    #[serde(default)]
    pub digest: String,
    #[serde(default)]
    pub staged_version: String,
    #[serde(default)]
    pub author: String,
    #[serde(default)]
    pub name: String,
    #[serde(default)]
    pub description: String,
    #[serde(default)]
    pub bundled: bool,
    #[serde(default)]
    pub review: String,
    #[serde(default)]
    pub facts: Option<FactsView>,
    #[serde(default)]
    pub adds: Vec<AddView>,
    #[serde(default)]
    pub tools: Vec<ToolView>,
    #[serde(default)]
    pub needs_keychain: bool,
    #[serde(default)]
    pub status: Vec<StatusLineView>,
    #[serde(default)]
    pub stopped: Vec<StoppedJobView>,
    #[serde(default)]
    pub left_out_by: Vec<AgentLimitView>,
    #[serde(default)]
    pub staged: Option<StagedView>,
    #[serde(default)]
    pub settings: Vec<SettingDecl>,
    #[serde(default)]
    pub settings_page: String,
}

#[cfg(test)]
mod tests {
    use super::*;

    fn a_record_decodes_with_its_optional_fields_missing() {
        let bare: RecordView =
            serde_json::from_str(r#"{"id":"git","desired":"enabled","state":"running"}"#).unwrap();
        let staged: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"disabled","state":"off","version":"0.9.0","stagedVersion":"0.9.1","reason":"x"}"#,
        )
        .unwrap();
        assert_eq!(
            (bare.reason.as_str(), bare.staged_version.as_str()),
            ("", "")
        );
        assert_eq!(
            (staged.staged_version.as_str(), staged.reason.as_str()),
            ("0.9.1", "x")
        );
        assert_eq!((bare.adds.len(), bare.tools.len()), (0, 0));
        assert_eq!((bare.description.as_str(), bare.facts), ("", None));
        assert!(!bare.bundled, "an engine that says nothing bundles nothing");
    }

    fn a_record_carries_its_status_lines_the_agents_without_it_and_waiting_update() {
        let listed: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"enabled","state":"running","status":[{"tone":"warning","text":"Not signed in"}],"leftOutBy":[{"agent":"Hermes","extensions":15},{"agent":"Small","extensions":2}],"staged":{"version":"2"}}"#,
        )
        .unwrap();
        let lines: Vec<&str> = listed
            .status
            .iter()
            .map(|line| line.text.as_str())
            .collect();
        assert_eq!(lines, ["Not signed in"]);
        let left: Vec<(&str, usize)> = listed
            .left_out_by
            .iter()
            .map(|limit| (limit.agent.as_str(), limit.extensions))
            .collect();
        assert_eq!(left, [("Hermes", 15), ("Small", 2)]);
        assert_eq!(
            listed.staged.map(|staged| staged.version),
            Some("2".to_owned())
        );
    }

    fn a_record_carries_what_the_manifest_adds_and_its_tools() {
        let listed: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"disabled","state":"off","adds":[{"kind":"ide-tab","title":"Workflows"}],"tools":[{"name":"run","description":"Run one"},{"name":"stop"}]}"#,
        )
        .unwrap();
        let adds: Vec<(&str, &str)> = listed
            .adds
            .iter()
            .map(|add| (add.kind.as_str(), add.title.as_str()))
            .collect();
        assert_eq!(adds, [("ide-tab", "Workflows")]);
        let tools: Vec<(&str, &str)> = listed
            .tools
            .iter()
            .map(|tool| (tool.name.as_str(), tool.description.as_str()))
            .collect();
        assert_eq!(tools, [("run", "Run one"), ("stop", "")]);
    }

    fn a_record_carries_its_declared_settings_and_settings_page() {
        let listed: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"disabled","state":"off","settingsPage":"ui/index.html#settings","settings":[{"key":"dw.fast","section":"Runs","title":"Fast","description":"d","type":"boolean","default":false,"scope":"space"}]}"#,
        )
        .unwrap();
        let declared: Vec<(&str, &str, bool)> = listed
            .settings
            .iter()
            .map(|decl| (decl.key.as_str(), decl.kind.as_str(), decl.space_scoped()))
            .collect();
        assert_eq!(declared, [("dw.fast", "boolean", true)]);
        assert_eq!(listed.settings_page, "ui/index.html#settings");
    }

    fn a_record_carries_its_description_and_the_facts_it_reports() {
        let listed: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"enabled","state":"running","bundled":true,"description":"Checklists.","facts":{"title":"Programs","rows":[{"label":"One","value":"1","tone":"neutral"}]}}"#,
        )
        .unwrap();
        let facts = listed.facts.unwrap();
        assert_eq!(listed.description, "Checklists.");
        assert!(listed.bundled);
        assert_eq!((facts.title.as_str(), facts.rows.len()), ("Programs", 1));
    }

    const CASES: [fn(); 5] = [
        a_record_carries_its_description_and_the_facts_it_reports,
        a_record_decodes_with_its_optional_fields_missing,
        a_record_carries_its_status_lines_the_agents_without_it_and_waiting_update,
        a_record_carries_what_the_manifest_adds_and_its_tools,
        a_record_carries_its_declared_settings_and_settings_page,
    ];

    #[test]
    fn a_record_decodes_what_the_daemon_lists() {
        for case in CASES {
            case();
        }
    }
}

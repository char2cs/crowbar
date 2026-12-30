use crate::extensions::declaration::declared::surface::setting_decl::SettingDecl;
use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::views::keychain::Keychain;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::declaration::views::settings_page::reported::agent_limit_view::AgentLimitView;
use crate::extensions::declaration::views::settings_page::reported::facts_view::FactsView;
use crate::extensions::declaration::views::settings_page::reported::status_line_view::StatusLineView;
use crate::extensions::declaration::views::settings_page::reported::stopped_job_view::StoppedJobView;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;
use crate::extensions::runtime::lifecycle::state::waiting_update::WaitingUpdate;

#[derive(Debug, Clone, PartialEq)]
pub struct Row {
    pub id: String,
    pub name: String,
    pub version: String,
    pub author: String,
    pub description: String,
    pub bundled: bool,
    pub desired: Desired,
    pub state: RunState,
    pub last_error: Option<String>,
    pub unreviewed: bool,
    pub update: WaitingUpdate,
    pub grants: Vec<GrantView>,
    pub keychain: Keychain,
    pub tools: usize,
    pub facts: Option<FactsView>,
    pub status: Vec<StatusLineView>,
    pub stopped: Vec<StoppedJobView>,
    pub left_out_by: Vec<AgentLimitView>,
    pub settings: Vec<SettingDecl>,
    pub settings_page: String,
}

impl Row {
    pub(crate) fn of(
        record: &RecordView,
        name: Option<&str>,
        grants: Vec<GrantView>,
        failure: Option<&String>,
    ) -> Self {
        let enabled = record.desired == Desired::Enabled;
        let asks = grants
            .iter()
            .any(|grant| grant.state == GrantState::NeedsApproval);
        let reported = Some(&record.reason).filter(|reason| !reason.is_empty());
        Self {
            id: record.id.clone(),
            name: Some(record.name.as_str())
                .filter(|listed| !listed.is_empty())
                .or(name)
                .unwrap_or(&record.id)
                .to_owned(),
            version: record.version.clone(),
            author: record.author.clone(),
            description: record.description.clone(),
            bundled: record.bundled,
            desired: record.desired,
            state: record.state,
            last_error: failure.or(reported).cloned(),
            unreviewed: !enabled && asks,
            update: WaitingUpdate::of(record),
            grants,
            keychain: Keychain::of(record),
            tools: record.tools.len(),
            facts: record.facts.clone(),
            status: record.status.clone(),
            stopped: record.stopped.clone(),
            left_out_by: record.left_out_by.clone(),
            settings: record.settings.clone(),
            settings_page: record.settings_page.clone(),
        }
    }

    pub fn enabled(&self) -> bool {
        self.desired == Desired::Enabled
    }

    pub(crate) fn offers_update(&self) -> bool {
        self.update.is_reviewable() && !self.unreviewed
    }

    pub(crate) fn lacks_approval(&self) -> bool {
        let grants = &self.grants;
        self.enabled()
            && grants
                .iter()
                .any(|grant| grant.state != GrantState::Approved)
    }

    pub fn needs_attention(&self) -> bool {
        let asks = self.unreviewed || self.update.is_waiting();
        asks || !self.stopped.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::views::settings_page::staged_view::StagedView;

    fn record(
        desired: &str,
        staged: &str,
        reason: &str,
    ) -> RecordView {
        let text = format!(
            r#"{{"id":"dw","desired":"{desired}","state":"off","reason":"{reason}","stagedVersion":"{staged}"}}"#
        );
        serde_json::from_str(&text).unwrap()
    }

    fn grant(state: &str) -> GrantView {
        let text = format!(r#"{{"extension":"dw","capability":"agents:start","state":"{state}"}}"#);
        serde_json::from_str(&text).unwrap()
    }

    fn row(
        record: &RecordView,
        grant_state: &str,
    ) -> Row {
        Row::of(record, None, vec![grant(grant_state)], None)
    }

    fn only_one_that_is_on_can_lack_an_approval() {
        let on = record("enabled", "", "");
        let lacking = ["needs-approval", "revoked", "expired"];
        assert!(lacking.iter().all(|state| row(&on, state).lacks_approval()));
        assert!(!row(&on, "approved").lacks_approval());
        assert!(!row(&record("disabled", "", ""), "revoked").lacks_approval());
    }

    fn an_update_is_offered_once_it_can_be_read_and_the_extension_was_reviewed() {
        let staged = RecordView {
            staged: Some(StagedView::default()),
            ..record("disabled", "2", "")
        };
        assert!(row(&staged, "approved").offers_update());
        assert!(
            !row(&staged, "needs-approval").offers_update(),
            "not yet turned on"
        );
        assert!(!row(&record("enabled", "2", ""), "approved").offers_update());
        assert!(!row(&record("disabled", "", ""), "approved").offers_update());
    }

    fn the_dots_follow_review_and_staged_updates() {
        let off = record("disabled", "", "");
        let on = record("enabled", "", "");
        assert!(row(&off, "needs-approval").unreviewed);
        assert!(!row(&off, "approved").unreviewed);
        assert!(!row(&off, "revoked").unreviewed);
        assert!(!row(&on, "needs-approval").unreviewed);
        let waiting = row(&record("enabled", "0.9.1", ""), "approved");
        assert!(waiting.update.is_waiting() && waiting.needs_attention());
        assert!(!row(&on, "approved").needs_attention());
        let mut stopped = record("enabled", "", "");
        stopped.stopped = vec![StoppedJobView {
            name: "fs.changed in /one".to_owned(),
            reason: "trapped".to_owned(),
        }];
        assert!(row(&stopped, "approved").needs_attention());
    }

    fn a_row_carries_the_status_lines_and_an_update_it_can_review() {
        let listed: RecordView = serde_json::from_str(
            r#"{"id":"dw","desired":"enabled","state":"running","status":[{"tone":"muted","text":"a"}],"leftOutBy":[{"agent":"Hermes","extensions":15}],"staged":{"version":"2"}}"#,
        )
        .unwrap();
        let shown = Row::of(&listed, None, Vec::new(), None);
        assert!(shown.update.is_reviewable() && shown.left_out_by == listed.left_out_by);
        assert_eq!(shown.status.len(), 1);
        let unwaited = Row::of(&record("enabled", "2", ""), None, Vec::new(), None);
        let version = "2".to_owned();
        assert_eq!(unwaited.update, WaitingUpdate::Announced { version });
    }

    fn a_row_shows_the_failure_then_the_engines_reason_and_is_named_by_its_entry_or_its_id() {
        let crashed = record("enabled", "", "crashed");
        let failure = "no space left".to_owned();
        let reported = Row::of(&crashed, None, Vec::new(), None);
        let failed = Row::of(&crashed, None, Vec::new(), Some(&failure));
        assert_eq!(reported.last_error.as_deref(), Some("crashed"));
        assert_eq!(failed.last_error.as_deref(), Some("no space left"));
        let calm = record("disabled", "", "");
        let named = Row::of(&calm, Some("Deterministic Workflows"), Vec::new(), None);
        assert_eq!(named.name, "Deterministic Workflows");
        assert_eq!(named.last_error, None);
        assert_eq!(Row::of(&calm, None, Vec::new(), None).name, "dw");
        let mut listed = record("disabled", "", "");
        listed.name = "Workflows".into();
        assert_eq!(Row::of(&listed, None, Vec::new(), None).name, "Workflows");
        assert!(!named.enabled());
        let mut carried = record("disabled", "", "");
        carried.bundled = true;
        assert!(Row::of(&carried, None, Vec::new(), None).bundled);
        assert!(!named.bundled);
    }

    const CASES: [fn(); 5] = [
        only_one_that_is_on_can_lack_an_approval,
        an_update_is_offered_once_it_can_be_read_and_the_extension_was_reviewed,
        the_dots_follow_review_and_staged_updates,
        a_row_carries_the_status_lines_and_an_update_it_can_review,
        a_row_shows_the_failure_then_the_engines_reason_and_is_named_by_its_entry_or_its_id,
    ];

    #[test]
    fn a_row_shows_what_its_record_says() {
        for case in CASES {
            case();
        }
    }
}

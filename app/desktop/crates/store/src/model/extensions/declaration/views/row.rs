use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::views::keychain::Keychain;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

#[derive(Debug, Clone, PartialEq)]
pub struct Row {
    pub id: String,
    pub name: String,
    pub version: String,
    pub author: String,
    pub desired: Desired,
    pub state: RunState,
    pub last_error: Option<String>,
    pub unreviewed: bool,
    pub update_waiting: bool,
    pub grants: Vec<GrantView>,
    pub keychain: Keychain,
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
            name: name.unwrap_or(&record.id).to_owned(),
            version: record.version.clone(),
            author: record.author.clone(),
            desired: record.desired,
            state: record.state,
            last_error: failure.or(reported).cloned(),
            unreviewed: !enabled && asks,
            update_waiting: !record.staged_version.is_empty(),
            grants,
            keychain: Keychain::of(record),
        }
    }

    pub fn enabled(&self) -> bool {
        self.desired == Desired::Enabled
    }

    pub fn needs_attention(&self) -> bool {
        self.unreviewed || self.update_waiting
    }
}

#[cfg(test)]
mod tests {
    use super::*;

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

    #[test]
    fn the_dots_follow_review_and_staged_updates() {
        let off = record("disabled", "", "");
        let on = record("enabled", "", "");
        assert!(row(&off, "needs-approval").unreviewed);
        assert!(!row(&off, "approved").unreviewed);
        assert!(!row(&off, "revoked").unreviewed);
        assert!(!row(&on, "needs-approval").unreviewed);
        let waiting = row(&record("enabled", "0.9.1", ""), "approved");
        assert!(waiting.update_waiting && waiting.needs_attention());
        assert!(!row(&on, "approved").needs_attention());
    }

    #[test]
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
        assert!(!named.enabled());
    }
}

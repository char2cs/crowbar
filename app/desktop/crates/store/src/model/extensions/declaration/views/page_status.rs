use protocol::{ExtensionId, ExtensionStatus, HostId, StatusKind};

use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::invocation::actions::page_answer::fitted;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;
use crate::store::Store;

impl Store {
    pub fn page_statuses(
        &self,
        host: &HostId,
    ) -> Vec<ExtensionStatus> {
        let rows = self.desk.extensions.on(host).rows();
        rows.iter().filter_map(Row::page_status).collect()
    }
}

impl Row {
    fn page_status(&self) -> Option<ExtensionStatus> {
        let id = ExtensionId::new(&self.id).ok()?;
        let kind = self.page_kind();
        let failed = matches!(kind, StatusKind::Unavailable);
        let reason = self.last_error.as_deref().filter(|_| failed);
        Some(ExtensionStatus::new(id, kind, reason.map(fitted)))
    }

    fn page_kind(&self) -> StatusKind {
        if self.desired == Desired::Disabled {
            return StatusKind::Disabled;
        }
        if self.is_broken() {
            return StatusKind::Unavailable;
        }
        let asks = self
            .grants
            .iter()
            .any(|grant| grant.state == GrantState::NeedsApproval);
        if self.enabled() && asks {
            return StatusKind::NeedsApproval;
        }
        StatusKind::Running
    }

    fn is_broken(&self) -> bool {
        matches!(
            self.state,
            RunState::Crashed
                | RunState::Backoff
                | RunState::QueueFailed
                | RunState::NeedsNewerCrowbar
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::views::settings_page::record_view::RecordView;

    type Case = (
        &'static str,
        &'static str,
        &'static str,
        StatusKind,
        Option<&'static str>,
    );

    const CASES: [Case; 8] = [
        ("disabled", "off", "", StatusKind::Disabled, None),
        (
            "enabled",
            "crashed",
            "",
            StatusKind::Unavailable,
            Some("why"),
        ),
        (
            "enabled",
            "backoff",
            "",
            StatusKind::Unavailable,
            Some("why"),
        ),
        (
            "enabled",
            "queue-failed",
            "",
            StatusKind::Unavailable,
            Some("why"),
        ),
        (
            "enabled",
            "needs-newer-crowbar",
            "",
            StatusKind::Unavailable,
            Some("why"),
        ),
        (
            "enabled",
            "running",
            "needs-approval",
            StatusKind::NeedsApproval,
            None,
        ),
        ("enabled", "running", "granted", StatusKind::Running, None),
        ("enabled", "idle", "", StatusKind::Running, None),
    ];

    fn row(
        desired: &str,
        state: &str,
        grant: &str,
    ) -> Row {
        let record =
            format!(r#"{{"id":"git","desired":"{desired}","state":"{state}","reason":"why"}}"#);
        let record: RecordView = serde_json::from_str(&record).unwrap();
        let granted = format!(r#"{{"extension":"git","capability":"net","state":"{grant}"}}"#);
        let grants = serde_json::from_str(&granted).into_iter().collect();
        Row::of(&record, None, grants, None)
    }

    #[test]
    fn a_row_stands_toward_its_pages_by_desire_then_health_then_approval() {
        for (desired, state, grant, kind, reason) in CASES {
            let status = row(desired, state, grant).page_status().unwrap();
            let held = status.reason().map(protocol::DisplayText::as_str);
            assert_eq!((status.status(), held), (kind, reason), "{desired} {state}");
        }
    }
}

use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::permissions::permission_label::permission_label;
use crate::extensions::declaration::settings_lists::{APPROVE, REVOKE};
use crate::extensions::declaration::views::row::Row;
use crate::store::pair::pairing::local_dates::day;

pub(crate) fn permissions(row: &Row) -> Vec<Record> {
    row.grants.iter().map(grant).collect()
}

fn grant(grant: &GrantView) -> Record {
    let record = Record::new(
        grant.capability.as_str(),
        permission_label(&grant.capability),
    );
    match grant.state {
        GrantState::Approved => record
            .line(Line::plain(approved_when(grant)).toned(Tone::Success))
            .action(RecordAction::new(REVOKE, "x", "Revoke").labelled("Revoke")),
        GrantState::NeedsApproval | GrantState::Revoked | GrantState::Unknown => record
            .line(Line::plain("Needs approval").toned(Tone::Warning))
            .action(RecordAction::new(APPROVE, "check", "Approve").labelled("Approve")),
    }
}

fn approved_when(grant: &GrantView) -> String {
    match (grant.basis.as_str(), grant.decided_at.as_deref()) {
        ("install", _) => "Approved · when Crowbar was installed".to_owned(),
        (_, Some(when)) => match day(when) {
            Some(day) => format!("Approved · {day}"),
            None => "Approved".to_owned(),
        },
        _ => "Approved".to_owned(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::{grant, row};
    use crate::extensions::runtime::lifecycle::state::run_state::RunState;

    #[test]
    fn an_approved_grant_offers_revoke_and_any_other_offers_approve() {
        let mut extension = row("dw", RunState::Running);
        extension.grants = vec![
            grant("process:git", GrantState::Approved, "install"),
            grant("agents:start", GrantState::Revoked, ""),
            grant("net:github.com", GrantState::NeedsApproval, ""),
        ];
        let listed = permissions(&extension);
        let facts: Vec<(&str, &str, &str)> = listed
            .iter()
            .map(|record| {
                let action = record.offered_action().map_or("", RecordAction::id);
                (record.title(), record.lines()[0].text(), action)
            })
            .collect();
        assert_eq!(
            facts,
            [
                ("Run git", "Approved · when Crowbar was installed", "revoke"),
                ("Start and move agents", "Needs approval", "approve"),
                ("Connect to github.com", "Needs approval", "approve"),
            ]
        );
    }

    #[test]
    fn an_approval_names_its_time_when_it_has_no_install_basis() {
        let mut decided = grant("mcp", GrantState::Approved, "turn-on");
        assert_eq!(approved_when(&decided), "Approved");
        decided.decided_at = Some("garbled".to_owned());
        assert_eq!(approved_when(&decided), "Approved");
        decided.decided_at = Some("2026-12-01T12:00:00Z".to_owned());
        assert_eq!(approved_when(&decided), "Approved · Dec 1, 2026");
    }
}

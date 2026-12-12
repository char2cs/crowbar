use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::grant_state::GrantState;
use crate::extensions::grant_view::GrantView;
use crate::extensions::permission_label::permission_label;
use crate::extensions::row::Row;
use crate::extensions::settings_lists::{APPROVE, REVOKE};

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
        (_, Some(when)) => format!("Approved · {when}"),
        _ => "Approved".to_owned(),
    }
}

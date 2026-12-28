use settings::{Line, PermissionSheet, Record, RecordAction, Tone};

use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::permissions::permission_label::permission_label;
use crate::extensions::declaration::settings_lists::page::basis::{
    basis, is_approved, usual_basis,
};
use crate::extensions::declaration::settings_lists::{APPROVE, REVOKE};
use crate::extensions::declaration::views::row::Row;

pub(crate) fn permissions(row: &Row) -> PermissionSheet {
    let usual = usual_basis(&row.grants);
    let permissions: Vec<Record> = row
        .grants
        .iter()
        .map(|grant| permission(grant, usual.as_deref()))
        .collect();
    PermissionSheet {
        name: row.name.clone(),
        note: usual.map(|usual| format!("{usual}.")),
        permissions,
    }
}

fn permission(
    grant: &GrantView,
    usual: Option<&str>,
) -> Record {
    let record = Record::new(
        grant.capability.as_str(),
        permission_label(&grant.capability),
    );
    if !is_approved(grant) {
        return record
            .line(Line::plain("Needs approval").toned(Tone::Warning))
            .action(RecordAction::text(APPROVE, "Approve"));
    }
    let own = basis(grant).unwrap_or_else(|| "Approved".to_owned());
    let own = Some(own).filter(|own| Some(own.as_str()) != usual);
    own.map(Line::plain)
        .into_iter()
        .fold(record, Record::line)
        .action(RecordAction::text(REVOKE, "Revoke"))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::permissions::grant_state::GrantState;
    use crate::extensions::declaration::settings_lists::test_support::{decided, grant, row};
    use crate::extensions::runtime::lifecycle::state::run_state::RunState;

    type Shown = (String, Option<String>, String);

    fn shown(grants: Vec<GrantView>) -> (Option<String>, Vec<Shown>) {
        let mut extension = row("dw", RunState::Running);
        extension.grants = grants;
        let sheet = permissions(&extension);
        assert_eq!(sheet.name, "DW");
        let listed = sheet.permissions.iter().map(|record| {
            let line = record.lines().first().map(|line| line.text().to_owned());
            let action = record.offered_action().map_or("", RecordAction::id);
            (record.title().to_owned(), line, action.to_owned())
        });
        (sheet.note, listed.collect())
    }

    fn of(
        title: &str,
        line: Option<&str>,
        action: &str,
    ) -> Shown {
        (title.to_owned(), line.map(str::to_owned), action.to_owned())
    }

    fn installed(capability: &str) -> GrantView {
        grant(capability, GrantState::Approved, "install")
    }

    fn rows_that_share_their_basis_say_it_once_above_them() {
        let (note, rows) = shown(vec![installed("process:git"), installed("mcp")]);
        let wanted = "Approved when Crowbar was installed.";
        assert_eq!(note.as_deref(), Some(wanted));
        assert_eq!(
            rows,
            [
                of("Run git", None, "revoke"),
                of("Give agents its tools", None, "revoke"),
            ]
        );
    }

    fn only_the_rows_that_differ_say_why() {
        let (note, rows) = shown(vec![
            installed("process:git"),
            installed("mcp"),
            installed("secret"),
            decided("net:github.com", "2026-12-01T12:00:00Z"),
            grant("agents:start", GrantState::Revoked, ""),
        ]);
        let wanted = "Approved when Crowbar was installed.";
        assert_eq!(note.as_deref(), Some(wanted));
        assert_eq!(
            rows.into_iter().skip(3).collect::<Vec<_>>(),
            [
                of(
                    "Connect to github.com",
                    Some("Approved Dec 1, 2026"),
                    "revoke"
                ),
                of("Start and move agents", Some("Needs approval"), "approve"),
            ]
        );
    }

    fn a_day_they_share_is_said_the_same_way() {
        const DEC_1: &str = "2026-12-01T12:00:00Z";
        let missing = grant("agents:start", GrantState::NeedsApproval, "");
        let (note, _) = shown(vec![decided("mcp", DEC_1), missing]);
        assert_eq!(note.as_deref(), Some("Approved Dec 1, 2026."));
    }

    fn with_no_usual_basis_each_row_says_its_own_and_nothing_stands_above() {
        let bare = grant("mcp", GrantState::Approved, "turn-on");
        let (note, rows) = shown(vec![installed("process:git"), bare]);
        assert_eq!(note, None);
        assert_eq!(
            rows,
            [
                of(
                    "Run git",
                    Some("Approved when Crowbar was installed"),
                    "revoke"
                ),
                of("Give agents its tools", Some("Approved"), "revoke"),
            ]
        );
    }

    const CASES: [fn(); 4] = [
        rows_that_share_their_basis_say_it_once_above_them,
        a_day_they_share_is_said_the_same_way,
        only_the_rows_that_differ_say_why,
        with_no_usual_basis_each_row_says_its_own_and_nothing_stands_above,
    ];

    #[test]
    fn the_sheet_says_how_each_permission_was_approved() {
        for case in CASES {
            case();
        }
    }
}

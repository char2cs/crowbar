use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::permissions::permission_label::permission_label;
use crate::extensions::declaration::settings_lists::PERMISSIONS;
use crate::extensions::declaration::settings_lists::page::basis::{
    basis, is_approved, usual_basis,
};
use crate::extensions::declaration::views::row::Row;

pub(crate) fn approval(row: &Row) -> Option<Record> {
    if row.grants.is_empty() {
        return None;
    }
    let missing: Vec<String> = row
        .grants
        .iter()
        .filter(|grant| !is_approved(grant))
        .map(|grant| permission_label(&grant.capability))
        .collect();
    let id = row.id.as_str();
    if missing.is_empty() {
        return Some(all_approved(id, &row.grants));
    }
    let named = Line::plain(missing.join(", ")).toned(Tone::Warning);
    Some(
        Record::new(id, needing(missing.len()))
            .line(named.wrapping())
            .action(RecordAction::text(PERMISSIONS, "Review…")),
    )
}

fn needing(count: usize) -> String {
    match count {
        1 => "1 needs your approval".to_owned(),
        many => format!("{many} need your approval"),
    }
}

fn all_approved(
    id: &str,
    grants: &[GrantView],
) -> Record {
    let title = match grants.len() {
        1 => "1 approved".to_owned(),
        many => format!("All {many} approved"),
    };
    let usual = usual_basis(grants);
    let shared = usual.filter(|usual| {
        let mut every = grants.iter().map(basis);
        every.all(|basis| basis.as_ref() == Some(usual))
    });
    shared
        .map(Line::plain)
        .into_iter()
        .fold(Record::new(id, title), Record::line)
        .action(RecordAction::text(PERMISSIONS, "Manage…"))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::permissions::grant_state::GrantState;
    use crate::extensions::declaration::settings_lists::test_support::{decided, grant, row};
    use crate::extensions::runtime::lifecycle::state::run_state::RunState;

    struct Case {
        grants: &'static [(&'static str, When)],
        title: &'static str,
        line: Option<(&'static str, Tone)>,
        button: &'static str,
    }

    #[derive(Clone, Copy)]
    enum When {
        Installed,
        Dec1,
        Missing,
        Revoked,
    }

    const INSTALLED: &str = "Approved when Crowbar was installed";

    const CASES: &[Case] = &[
        Case {
            grants: &[("mcp", When::Installed)],
            title: "1 approved",
            line: Some((INSTALLED, Tone::Neutral)),
            button: "Manage…",
        },
        Case {
            grants: &[("mcp", When::Installed), ("fs:read", When::Installed)],
            title: "All 2 approved",
            line: Some((INSTALLED, Tone::Neutral)),
            button: "Manage…",
        },
        Case {
            grants: &[("mcp", When::Dec1)],
            title: "1 approved",
            line: Some(("Approved Dec 1, 2026", Tone::Neutral)),
            button: "Manage…",
        },
        Case {
            grants: &[
                ("mcp", When::Installed),
                ("secret", When::Installed),
                ("fs:read", When::Dec1),
            ],
            title: "All 3 approved",
            line: None,
            button: "Manage…",
        },
        Case {
            grants: &[("mcp", When::Installed), ("process:git", When::Revoked)],
            title: "1 needs your approval",
            line: Some(("Run git", Tone::Warning)),
            button: "Review…",
        },
        Case {
            grants: &[
                ("agents:start", When::Missing),
                ("net:github.com", When::Missing),
                ("mcp", When::Installed),
            ],
            title: "2 need your approval",
            line: Some((
                "Start and move agents, Connect to github.com",
                Tone::Warning,
            )),
            button: "Review…",
        },
    ];

    fn granted(&(capability, when): &(&'static str, When)) -> GrantView {
        match when {
            When::Installed => grant(capability, GrantState::Approved, "install"),
            When::Dec1 => decided(capability, "2026-12-01T12:00:00Z"),
            When::Missing => grant(capability, GrantState::NeedsApproval, ""),
            When::Revoked => grant(capability, GrantState::Revoked, "install"),
        }
    }

    #[test]
    fn one_row_sums_up_the_permissions_and_names_the_missing_ones() {
        for case in CASES {
            let mut extension = row("dw", RunState::Running);
            extension.grants = case.grants.iter().map(granted).collect();
            let shown = approval(&extension).unwrap();
            let said = shown.lines().first().map(|line| (line.text(), line.tone()));
            let action = shown.offered_action().unwrap();
            assert_eq!(
                (shown.id(), shown.title(), said),
                ("dw", case.title, case.line)
            );
            assert_eq!(
                (action.id(), action.label()),
                (PERMISSIONS, Some(case.button))
            );
        }
    }

    #[test]
    fn an_extension_that_asks_for_nothing_has_no_row() {
        assert_eq!(approval(&row("dw", RunState::Running)), None);
    }
}

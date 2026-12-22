use settings::{Line, Record, RecordAction, RecordFlag, Tone};

use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::permission_label::permission_label;
use crate::extensions::declaration::settings_lists::{APPROVE_GRANT, ENABLED, REVIEW};
use crate::extensions::declaration::views::row::Row;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

pub(crate) fn overview(rows: &[Row]) -> Vec<Record> {
    rows.iter().map(entry).collect()
}

fn entry(row: &Row) -> Record {
    let record = Record::new(row.id.as_str(), row.name.as_str())
        .line(Line::plain(identity(row)))
        .line(state_line(row));
    let review = row
        .unreviewed
        .then(|| RecordAction::new(REVIEW, "eye", "Review").labelled("Review"));
    let switch = (!row.unreviewed).then(|| switch(row));
    let waiting = row
        .update_waiting
        .then(|| Line::plain("Update waiting for review").toned(Tone::Pending));
    let record = review.into_iter().fold(record, Record::action);
    let record = switch.into_iter().fold(record, Record::flag);
    let record = waiting.into_iter().fold(record, Record::update_waiting);
    with_approval(record, row)
}

fn with_approval(
    record: Record,
    row: &Row,
) -> Record {
    let wanted = row
        .grants
        .iter()
        .find(|grant| grant.state == GrantState::NeedsApproval);
    let Some(grant) = wanted.filter(|_| !row.unreviewed) else {
        return record;
    };
    let asks = format!("Needs approval · {}", permission_label(&grant.capability));
    let approve = format!("{APPROVE_GRANT}{}", grant.capability);
    record
        .line(Line::plain(asks).toned(Tone::Warning))
        .action(RecordAction::new(approve, "check", "Approve").labelled("Approve"))
}

pub(super) fn identity(row: &Row) -> String {
    let author = Some(row.author.as_str())
        .filter(|author| !author.is_empty())
        .unwrap_or("unknown author");
    format!("{} · {author}", row.version)
}

pub(super) fn state_line(row: &Row) -> Line {
    let reason = row.last_error.as_deref().unwrap_or_default();
    match row.state {
        RunState::Crashed => Line::plain(format!("Crashed: {reason}")).toned(Tone::Error),
        RunState::QueueFailed => Line::plain(format!("queue-failed: {reason}")).toned(Tone::Error),
        RunState::NeedsNewerCrowbar => Line::plain("Needs a newer Crowbar").toned(Tone::Warning),
        RunState::Backoff => Line::plain("Restarting").toned(Tone::Pending),
        RunState::Running | RunState::Idle => Line::plain("On").toned(Tone::Success),
        RunState::Off | RunState::Unknown => off_line(row),
    }
}

fn off_line(row: &Row) -> Line {
    match row.last_error.as_deref() {
        Some(reason) => Line::plain(format!("Off: {reason}")).toned(Tone::Error),
        None => Line::plain("Off"),
    }
}

pub(super) fn switch(row: &Row) -> RecordFlag {
    let flag = RecordFlag::new(ENABLED, "On");
    if row.enabled() {
        return flag.on();
    }
    flag
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::{grant, row};

    type Fact<'a> = (&'a str, Option<&'a str>, usize, bool);

    fn a_listed_extension_shows_its_state_and_a_switch_or_review() {
        let mut crashed = row("dw", RunState::Crashed);
        crashed.last_error = Some("boom".to_owned());
        let mut unreviewed = row("rv", RunState::Off);
        unreviewed.unreviewed = true;
        unreviewed.update_waiting = true;
        let listed = overview(&[row("git", RunState::Running), crashed, unreviewed]);
        let facts: Vec<Fact<'_>> = listed
            .iter()
            .map(|record| {
                (
                    record.id(),
                    record.lines().get(1).map(Line::text),
                    record.flags().len(),
                    record.offered_action().is_some(),
                )
            })
            .collect();
        assert_eq!(
            facts,
            [
                ("git", Some("On"), 1, false),
                ("dw", Some("Crashed: boom"), 1, false),
                ("rv", Some("Off"), 0, true),
            ]
        );
        assert!(listed[2].update_waiting_line().is_some());
        assert_eq!(listed[0].lines()[0].text(), "1.0.0 · Crowbar");
    }

    type Asked = (Vec<String>, Option<String>);

    fn with_grants() -> Row {
        let mut extension = row("dw", RunState::Running);
        extension.grants = vec![
            grant("mcp", GrantState::Revoked, ""),
            grant("process:git", GrantState::Approved, ""),
            grant("agents:start", GrantState::NeedsApproval, ""),
            grant("secret", GrantState::NeedsApproval, ""),
        ];
        extension
    }

    fn asked(extension: Row) -> Asked {
        let record = overview(&[extension]).remove(0);
        let lines = record.lines().iter().skip(2);
        let lines = lines.map(|line| line.text().to_owned()).collect();
        let action = record.offered_action().map(|held| held.id().to_owned());
        (lines, action)
    }

    fn a_reviewed_extension_asks_for_its_first_unapproved_grant_and_an_unreviewed_one_only_for_review()
     {
        let reviewed = (
            vec!["Needs approval · Start and move agents".to_owned()],
            Some("approve:agents:start".to_owned()),
        );
        let unreviewed = (Vec::new(), Some("review".to_owned()));
        let waiting = Row {
            unreviewed: true,
            ..with_grants()
        };
        assert_eq!([with_grants(), waiting].map(asked), [reviewed, unreviewed]);
    }

    fn states_read_as_the_page_words_them() {
        let mut failed = row("dw", RunState::QueueFailed);
        failed.last_error = Some("no disk".to_owned());
        assert_eq!(state_line(&failed).text(), "queue-failed: no disk");
        let mut refused = row("dw", RunState::Off);
        refused.last_error = Some("no space left".to_owned());
        assert_eq!(state_line(&refused).text(), "Off: no space left");
        assert_eq!(state_line(&row("dw", RunState::Off)).text(), "Off");
        let mut nameless = row("dw", RunState::Off);
        nameless.author.clear();
        assert_eq!(identity(&nameless), "1.0.0 · unknown author");
    }

    const CASES: [fn(); 3] = [
        a_listed_extension_shows_its_state_and_a_switch_or_review,
        a_reviewed_extension_asks_for_its_first_unapproved_grant_and_an_unreviewed_one_only_for_review,
        states_read_as_the_page_words_them,
    ];

    #[test]
    fn each_extension_is_listed_with_what_it_shows_and_asks() {
        for case in CASES {
            case();
        }
    }
}

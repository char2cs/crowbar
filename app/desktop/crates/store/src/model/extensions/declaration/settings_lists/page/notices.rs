use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::settings_lists::{NEEDS_APPROVAL, REVIEW};
use crate::extensions::declaration::views::keychain::Keychain;
use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::reported::agent_limit_view::AgentLimitView;

const APPROVAL: &str = "approval";
const UPDATE: &str = "update";
const KEYCHAIN: &str = "keychain";
const LEFT_OUT: &str = "left-out";
const NO_KEYCHAIN: &str = "It stores secrets, and there is no keychain to keep them in.";

pub(crate) fn notices(row: &Row) -> Vec<Record> {
    let keychain = (row.keychain == Keychain::Needed)
        .then(|| warned((KEYCHAIN, "Needs a keychain"), NO_KEYCHAIN));
    [
        unreviewed(row),
        unapproved(row),
        update(row),
        keychain,
        left_out(&row.left_out_by),
    ]
    .into_iter()
    .flatten()
    .collect()
}

fn warned(
    (id, title): (&str, &str),
    why: &str,
) -> Record {
    Record::new(id, title).line(warning(why))
}

fn warning(text: impl Into<String>) -> Line {
    Line::plain(text).toned(Tone::Warning).wrapping()
}

fn left_out(by: &[AgentLimitView]) -> Option<Record> {
    let names: Vec<&str> = by.iter().map(|limit| limit.agent.as_str()).collect();
    let (last, before) = names.split_last()?;
    let named = match before {
        [] => (*last).to_owned(),
        _ => format!("{} and {last}", before.join(", ")),
    };
    let record = Record::new(LEFT_OUT, format!("Not given to {named} agents"));
    Some(by.iter().map(takes).fold(record, Record::line))
}

fn takes(limit: &AgentLimitView) -> Line {
    let AgentLimitView { agent, extensions } = limit;
    let counted = match extensions {
        1 => "1 extension".to_owned(),
        _ => format!("{extensions} extensions"),
    };
    warning(format!("{agent} takes at most {counted} with tools."))
}

fn review() -> RecordAction {
    RecordAction::text(REVIEW, "Review")
}

fn unreviewed(row: &Row) -> Option<Record> {
    row.unreviewed.then(|| {
        Record::new(row.id.as_str(), "Not turned on")
            .line(Line::plain("Review what it adds before it runs.").wrapping())
    })
}

fn unapproved(row: &Row) -> Option<Record> {
    row.lacks_approval()
        .then(|| warned((APPROVAL, "Needs approval"), NEEDS_APPROVAL))
}

fn update(row: &Row) -> Option<Record> {
    if !row.update.is_waiting() {
        return None;
    }
    let action = row.offers_update().then(review);
    let id = action.as_ref().map_or(UPDATE, |_| row.id.as_str());
    let brings = row.update.version().map(warning);
    let refusal = row.update.refusal();
    let refusal = refusal.map(|reason| Line::plain(reason).toned(Tone::Error).wrapping());
    let record = brings
        .into_iter()
        .chain(refusal)
        .fold(Record::new(id, "Update waiting for review"), Record::line);
    Some(action.into_iter().fold(record, Record::action))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::permissions::grant_state::GrantState;
    use crate::extensions::declaration::settings_lists::test_support::{grant, reviewable, row};
    use crate::extensions::runtime::lifecycle::state::desired::Desired;
    use crate::extensions::runtime::lifecycle::state::run_state::RunState;
    use crate::extensions::runtime::lifecycle::state::waiting_update::WaitingUpdate;

    const HERMES: &str = "Hermes takes at most 15 extensions with tools.";

    fn limit(
        agent: &str,
        extensions: usize,
    ) -> AgentLimitView {
        let agent = agent.to_owned();
        AgentLimitView { agent, extensions }
    }

    type Notice = (String, Vec<(String, Tone)>, Option<String>);

    fn told(row: &Row) -> Vec<Notice> {
        let told = |record: Record| {
            let lines = record.lines().iter();
            let lines = lines.map(|line| (line.text().to_owned(), line.tone()));
            let action = record.offered_action().map(|action| action.id().to_owned());
            (record.title().to_owned(), lines.collect(), action)
        };
        notices(row).into_iter().map(told).collect()
    }

    fn notice(
        title: &str,
        lines: &[(&str, Tone)],
        action: Option<&str>,
    ) -> Notice {
        let lines = lines.iter().map(|(text, tone)| ((*text).to_owned(), *tone));
        (title.to_owned(), lines.collect(), action.map(str::to_owned))
    }

    fn a_healthy_extension_is_told_nothing_about() {
        assert_eq!(told(&row("dw", RunState::Running)), []);
        assert_eq!(
            told(&row("dw", RunState::Crashed)),
            [],
            "the banner says it"
        );
    }

    fn one_that_is_on_without_all_it_asks_for_says_how_to_approve_and_names_nothing() {
        let mut extension = row("dw", RunState::Running);
        extension.grants = vec![grant("agents:start", GrantState::Revoked)];
        let said = notice("Needs approval", &[(NEEDS_APPROVAL, Tone::Warning)], None);
        assert_eq!(told(&extension), [said]);
        extension.desired = Desired::Disabled;
        assert_eq!(told(&extension), [], "turning it on approves");
    }

    fn a_waiting_update_says_its_version_and_why_it_was_refused_and_lists_no_permission() {
        const TITLE: &str = "Update waiting for review";
        let mut extension = row("dw", RunState::Running);
        extension.update = reviewable("0.9.1", None);
        let offered = notice(TITLE, &[("0.9.1", Tone::Warning)], Some("review"));
        assert_eq!(told(&extension), [offered]);
        extension.update = reviewable("0.9.1", Some("no disk"));
        let lines = [("0.9.1", Tone::Warning), ("no disk", Tone::Error)];
        assert_eq!(told(&extension), [notice(TITLE, &lines, Some("review"))]);
        let version = "0.9.1".to_owned();
        extension.update = WaitingUpdate::Announced { version };
        let announced = notice(TITLE, &[("0.9.1", Tone::Warning)], None);
        assert_eq!(told(&extension), [announced], "nothing to review yet");
    }

    fn an_unreviewed_extension_is_reviewed_by_its_switch_and_offers_nothing_else() {
        let mut extension = row("dw", RunState::Off);
        extension.unreviewed = true;
        extension.update = reviewable("2", None);
        let listed = notices(&extension);
        let shown: Vec<(&str, &str, bool)> = listed
            .iter()
            .map(|record| {
                (
                    record.id(),
                    record.title(),
                    record.offered_action().is_some(),
                )
            })
            .collect();
        assert_eq!(
            shown,
            [
                ("dw", "Not turned on", false),
                ("update", "Update waiting for review", false),
            ]
        );
    }

    fn a_missing_keychain_and_being_left_out_are_warned_about() {
        let mut extension = row("dw", RunState::Running);
        extension.keychain = Keychain::Needed;
        extension.left_out_by = vec![limit("Hermes", 15)];
        assert_eq!(
            told(&extension),
            [
                notice("Needs a keychain", &[(NO_KEYCHAIN, Tone::Warning)], None),
                notice(
                    "Not given to Hermes agents",
                    &[(HERMES, Tone::Warning)],
                    None
                ),
            ]
        );
    }

    fn every_agent_without_room_is_named_with_what_it_takes() {
        const SMALL: &str = "Small takes at most 1 extension with tools.";
        const ADDED: &str = "Added takes at most 3 extensions with tools.";
        let mut extension = row("dw", RunState::Running);
        extension.left_out_by = vec![limit("Hermes", 15), limit("Small", 1)];
        let lines = [(HERMES, Tone::Warning), (SMALL, Tone::Warning)];
        let two = notice("Not given to Hermes and Small agents", &lines, None);
        assert_eq!(told(&extension), [two]);
        extension.left_out_by.insert(0, limit("Added", 3));
        let lines = [ADDED, HERMES, SMALL].map(|text| (text, Tone::Warning));
        let three = notice("Not given to Added, Hermes and Small agents", &lines, None);
        assert_eq!(told(&extension), [three]);
    }

    const CASES: [fn(); 6] = [
        a_healthy_extension_is_told_nothing_about,
        one_that_is_on_without_all_it_asks_for_says_how_to_approve_and_names_nothing,
        a_waiting_update_says_its_version_and_why_it_was_refused_and_lists_no_permission,
        an_unreviewed_extension_is_reviewed_by_its_switch_and_offers_nothing_else,
        a_missing_keychain_and_being_left_out_are_warned_about,
        every_agent_without_room_is_named_with_what_it_takes,
    ];

    #[test]
    fn only_what_needs_a_word_gets_a_row() {
        for case in CASES {
            case();
        }
    }
}

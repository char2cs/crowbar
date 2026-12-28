use settings::{Line, Record, RecordAction, Tone};

use crate::extensions::declaration::permissions::permission_label::permission_label;
use crate::extensions::declaration::settings_lists::REVIEW;
use crate::extensions::declaration::views::keychain::Keychain;
use crate::extensions::declaration::views::row::Row;

const UPDATE: &str = "update";
const KEYCHAIN: &str = "keychain";
const LEFT_OUT: &str = "left-out";
const NO_KEYCHAIN: &str = "It stores secrets, and there is no keychain to keep them in.";
const LEFT_OUT_OF_HERMES: &str = "Not given to Hermes agents";
const HERMES_LIMIT: &str = "Hermes takes at most 15 extensions with tools.";

pub(crate) fn notices(row: &Row) -> Vec<Record> {
    let keychain = (row.keychain == Keychain::Needed)
        .then(|| warned((KEYCHAIN, "Needs a keychain"), NO_KEYCHAIN));
    let left_out = row
        .hermes_left_out
        .then(|| warned((LEFT_OUT, LEFT_OUT_OF_HERMES), HERMES_LIMIT));
    [unreviewed(row), update(row), keychain, left_out]
        .into_iter()
        .flatten()
        .collect()
}

fn warned(
    (id, title): (&str, &str),
    why: &str,
) -> Record {
    Record::new(id, title).line(Line::plain(why).toned(Tone::Warning).wrapping())
}

fn review() -> RecordAction {
    RecordAction::text(REVIEW, "Review")
}

fn unreviewed(row: &Row) -> Option<Record> {
    row.unreviewed.then(|| {
        Record::new(row.id.as_str(), "Not turned on")
            .line(Line::plain("Review what it adds before it runs.").wrapping())
            .action(review())
    })
}

fn update(row: &Row) -> Option<Record> {
    if !row.update.is_waiting() {
        return None;
    }
    let offered = row.update.is_reviewable() && !row.unreviewed;
    let action = offered.then(review);
    let id = action.as_ref().map_or(UPDATE, |_| row.id.as_str());
    let brings = brought(row).map(|text| Line::plain(text).toned(Tone::Warning).wrapping());
    let refusal = row.update.refusal();
    let refusal = refusal.map(|reason| Line::plain(reason).toned(Tone::Error).wrapping());
    let record = brings
        .into_iter()
        .chain(refusal)
        .fold(Record::new(id, "Update waiting for review"), Record::line);
    Some(action.into_iter().fold(record, Record::action))
}

fn brought(row: &Row) -> Option<String> {
    let asks: Vec<String> = row
        .update
        .asks()
        .iter()
        .map(|capability| permission_label(capability).to_lowercase())
        .collect();
    let asks = (!asks.is_empty()).then(|| format!("asks to {}", asks.join(", ")));
    let version = row.update.version().map(str::to_owned);
    let said: Vec<String> = version.into_iter().chain(asks).collect();
    (!said.is_empty()).then(|| said.join(" · "))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::{reviewable, row};
    use crate::extensions::runtime::lifecycle::state::run_state::RunState;
    use crate::extensions::runtime::lifecycle::state::waiting_update::WaitingUpdate;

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

    fn a_waiting_update_says_its_version_what_it_asks_for_and_why_it_was_refused() {
        const TITLE: &str = "Update waiting for review";
        let mut extension = row("dw", RunState::Running);
        extension.update = reviewable("0.9.1", &["net:github.com", "process:rm"], None);
        let asks = "0.9.1 · asks to connect to github.com, run rm";
        let offered = notice(TITLE, &[(asks, Tone::Warning)], Some("review"));
        assert_eq!(told(&extension), [offered]);
        extension.update = reviewable("0.9.1", &[], Some("no disk"));
        let lines = [("0.9.1", Tone::Warning), ("no disk", Tone::Error)];
        assert_eq!(told(&extension), [notice(TITLE, &lines, Some("review"))]);
        let version = "0.9.1".to_owned();
        extension.update = WaitingUpdate::Announced { version };
        let announced = notice(TITLE, &[("0.9.1", Tone::Warning)], None);
        assert_eq!(told(&extension), [announced], "nothing to review yet");
    }

    fn an_unreviewed_extension_is_reviewed_once_and_its_records_keep_ids_of_their_own() {
        let mut extension = row("dw", RunState::Off);
        extension.unreviewed = true;
        extension.update = reviewable("2", &[], None);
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
                ("dw", "Not turned on", true),
                ("update", "Update waiting for review", false),
            ]
        );
    }

    fn a_missing_keychain_and_being_left_out_are_warned_about() {
        let mut extension = row("dw", RunState::Running);
        extension.keychain = Keychain::Needed;
        extension.hermes_left_out = true;
        assert_eq!(
            told(&extension),
            [
                notice("Needs a keychain", &[(NO_KEYCHAIN, Tone::Warning)], None),
                notice(LEFT_OUT_OF_HERMES, &[(HERMES_LIMIT, Tone::Warning)], None),
            ]
        );
    }
    const CASES: [fn(); 4] = [
        a_healthy_extension_is_told_nothing_about,
        a_waiting_update_says_its_version_what_it_asks_for_and_why_it_was_refused,
        an_unreviewed_extension_is_reviewed_once_and_its_records_keep_ids_of_their_own,
        a_missing_keychain_and_being_left_out_are_warned_about,
    ];

    #[test]
    fn only_what_needs_a_word_gets_a_row() {
        for case in CASES {
            case();
        }
    }
}

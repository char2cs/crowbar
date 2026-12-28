use settings::{Card, Fact, Line, Tone};

use crate::extensions::declaration::views::row::Row;
use crate::extensions::declaration::views::settings_page::reported::fact_view::FactView;
use crate::extensions::declaration::views::settings_page::reported::status_line_view::StatusLineView;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;

pub(crate) fn cards(row: &Row) -> Vec<Card> {
    [Some(activity(row)), reported(row), Some(about(row))]
        .into_iter()
        .flatten()
        .collect()
}

fn activity(row: &Row) -> Card {
    let card = Card::new("Activity").fact(Fact::new("State", state(row)));
    let tools = (row.tools > 0).then(|| Line::plain(row.tools.to_string()));
    let tools = tools.map(|count| Fact::new("Agent tools", count));
    let card = tools.into_iter().fold(card, Card::fact);
    row.status
        .iter()
        .map(StatusLineView::line)
        .fold(card, Card::line)
}

fn state(row: &Row) -> Line {
    if row.unreviewed {
        return Line::plain("Not turned on");
    }
    match row.state {
        RunState::Running | RunState::Idle => Line::plain("Running"),
        RunState::Off | RunState::Unknown => Line::plain("Off"),
        RunState::Crashed => Line::plain("Crashed").toned(Tone::Error),
        RunState::QueueFailed => Line::plain("Not installed").toned(Tone::Error),
        RunState::NeedsNewerCrowbar => Line::plain("Needs a newer Crowbar").toned(Tone::Warning),
    }
}

fn reported(row: &Row) -> Option<Card> {
    let facts = row.facts.as_ref().filter(|facts| !facts.rows.is_empty())?;
    let title = Some(facts.title.as_str())
        .filter(|title| !title.is_empty())
        .unwrap_or(&row.name);
    let rows = facts.rows.iter().map(FactView::fact);
    Some(rows.fold(Card::new(title), Card::fact))
}

fn about(row: &Row) -> Card {
    let author = Some(row.author.as_str())
        .filter(|author| !author.is_empty())
        .unwrap_or("Unknown");
    let version = Some(row.version.as_str()).filter(|version| !version.is_empty());
    let version = version.map(|version| Fact::new("Version", Line::plain(version)));
    let update = row
        .update
        .is_waiting()
        .then(|| Fact::new("Update", waiting(row)));
    version
        .into_iter()
        .chain([Fact::new("Author", Line::plain(author))])
        .chain(update)
        .fold(Card::new("About"), Card::fact)
}

fn waiting(row: &Row) -> Line {
    let version = row
        .update
        .version()
        .map(|version| format!("{version} waiting"));
    Line::plain(version.unwrap_or_else(|| "Waiting".to_owned())).toned(Tone::Warning)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::declaration::settings_lists::test_support::{reviewable, row};

    fn read(card: &Card) -> Vec<(&str, &str, Tone)> {
        let facts = card.facts().iter();
        facts
            .map(|fact| (fact.label(), fact.value().text(), fact.value().tone()))
            .collect()
    }

    fn titles(cards: &[Card]) -> Vec<&str> {
        cards.iter().map(Card::title).collect()
    }

    #[test]
    fn each_state_reads_as_one_word_and_only_a_bad_one_is_toned() {
        let cases = [
            (RunState::Running, "Running", Tone::Neutral),
            (RunState::Idle, "Running", Tone::Neutral),
            (RunState::Off, "Off", Tone::Neutral),
            (RunState::Unknown, "Off", Tone::Neutral),
            (RunState::Crashed, "Crashed", Tone::Error),
            (RunState::QueueFailed, "Not installed", Tone::Error),
            (
                RunState::NeedsNewerCrowbar,
                "Needs a newer Crowbar",
                Tone::Warning,
            ),
        ];
        for (held, word, tone) in cases {
            assert_eq!(state(&row("dw", held)), Line::plain(word).toned(tone));
        }
        let mut unreviewed = row("dw", RunState::Off);
        unreviewed.unreviewed = true;
        assert_eq!(state(&unreviewed), Line::plain("Not turned on"));
    }

    #[test]
    fn what_an_extension_reports_stands_between_its_activity_and_what_it_is() {
        let mut extension = row("git", RunState::Running);
        extension.tools = 8;
        extension.update = reviewable("0.9.1", &[], None);
        extension.status = vec![StatusLineView {
            tone: "warning".to_owned(),
            text: "Not signed in".to_owned(),
        }];
        extension.facts = serde_json::from_str(
            r#"{"title":"Programs","rows":[{"label":"One","value":"2.54.0"}]}"#,
        )
        .unwrap();
        let cards = cards(&extension);
        assert_eq!(titles(&cards), ["Activity", "Programs", "About"]);
        let [activity, programs, about] = cards.as_slice() else {
            panic!("three cards");
        };
        assert_eq!(
            read(activity),
            [
                ("State", "Running", Tone::Neutral),
                ("Agent tools", "8", Tone::Neutral)
            ]
        );
        assert_eq!(
            activity.lines(),
            [Line::plain("Not signed in").toned(Tone::Warning)]
        );
        assert_eq!(read(programs), [("One", "2.54.0", Tone::Neutral)]);
        assert_eq!(
            read(about),
            [
                ("Version", "1.0.0", Tone::Neutral),
                ("Author", "Crowbar", Tone::Neutral),
                ("Update", "0.9.1 waiting", Tone::Warning),
            ]
        );
    }

    #[test]
    fn an_older_daemon_reports_no_facts_and_an_untitled_card_takes_the_name() {
        let mut extension = row("dw", RunState::Running);
        extension.author.clear();
        let bare = cards(&extension);
        assert_eq!(titles(&bare), ["Activity", "About"]);
        assert_eq!(read(&bare[0]), [("State", "Running", Tone::Neutral)]);
        assert_eq!(read(&bare[1])[1], ("Author", "Unknown", Tone::Neutral));
        extension.facts = serde_json::from_str(r#"{"rows":[{"label":"One"}]}"#).unwrap();
        assert_eq!(titles(&cards(&extension)), ["Activity", "DW", "About"]);
        extension.facts = serde_json::from_str(r#"{"title":"Programs"}"#).unwrap();
        assert_eq!(titles(&cards(&extension)), ["Activity", "About"]);
    }
}

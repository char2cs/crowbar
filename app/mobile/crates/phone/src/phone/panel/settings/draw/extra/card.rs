use settings::{Card, CardSource, Fact, Line};
use sheet::{Control, Row, Section, Tone};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::draw::record::tone_of;

const LINE: &str = "\n";

pub(in crate::phone::panel::settings::draw) fn sections(
    drawing: &Drawing<'_>,
    cards: &CardSource,
) -> Vec<Section> {
    let cards = drawing.source.records.cards(cards);
    cards.iter().map(section).collect()
}

fn section(card: &Card) -> Section {
    let id = format!("card:{}", card.title());
    let row = |fact: &Fact| row(&id, fact);
    Section {
        title: Some(card.title().to_owned()),
        detail: joined(card.lines()),
        ..piece::section(&id, card.facts().iter().map(row).collect())
    }
}

fn joined(lines: &[Line]) -> Option<String> {
    let lines: Vec<String> = lines.iter().map(Line::told).collect();
    (!lines.is_empty()).then(|| lines.join(LINE))
}

fn row(
    card: &str,
    fact: &Fact,
) -> Row {
    let mut tones = fact.notes().iter().chain([fact.value()]).map(Line::tone);
    let loud = tones.find(|tone| *tone != settings::Tone::Neutral);
    let text = fact.value().told();
    Row {
        detail: joined(fact.notes()),
        tone: loud.map_or(Tone::Neutral, tone_of),
        controls: vec![Control::Readout { text }],
        ..piece::row(&format!("{card}:{}", fact.label()), fact.label())
    }
}

#[cfg(test)]
mod tests {
    use settings::CardSource;

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn what_an_agent_reports_stands_below_the_list() {
        let signed = Fact::new("Account", Line::plain("Signed in"))
            .note(Line::plain("Ends soon").toned(settings::Tone::Warning));
        let card = Card::new("First")
            .fact(signed)
            .line(Line::plain("Used today"));
        let mut room = Room::open(backend().with_cards(CardSource::Agents, vec![card]));
        room.press("root:providers/open");
        let section = room.page().sections.pop().unwrap();
        assert_eq!(section.title.as_deref(), Some("First"));
        assert_eq!(section.detail.as_deref(), Some("Used today"));
        let row = &section.rows[0];
        assert_eq!(row.detail.as_deref(), Some("Ends soon"));
        assert_eq!(row.tone, Tone::Warning);
        let text = "Signed in".to_owned();
        assert_eq!(row.controls, [Control::Readout { text }]);
    }
}

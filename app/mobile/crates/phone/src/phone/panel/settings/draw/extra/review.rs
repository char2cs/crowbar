use settings::{ReviewItem, ReviewSection, ShownReview};
use sheet::{Page, Role, Row, Section};

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::place::Place;

const CHANGED: &str = "This changed while you had it open. Check it again.";
const NOT_NOW: &str = "Not now";
const LINE: &str = "\n";

pub(in crate::phone::panel::settings::draw) fn page(
    drawing: &mut Drawing<'_>,
    (place, extension): (&Place, &str),
    shown: &ShownReview,
) -> Page {
    let (id, review) = (place.id(), &shown.review);
    let changed = shown.has_changed().then(|| CHANGED.to_owned());
    let said: Vec<String> = changed.into_iter().chain(review.identity()).collect();
    let accepted = Deed::Accept(extension.to_owned(), review.clone());
    let buttons = [
        (NOT_NOW, Role::Cancel, Deed::Back),
        (review.go(), Role::Main, accepted),
    ];
    let buttons = buttons.map(|(title, role, deed)| {
        let button = drawing.offer((&id, title), deed);
        piece::button((button, title), role)
    });
    Page {
        title: review.question(),
        detail: Some(said.join(LINE)),
        sections: review.sections().iter().map(section).collect(),
        buttons: buttons.into(),
        id,
    }
}

fn section(section: &ReviewSection) -> Section {
    let id = format!("review:{}", section.heading);
    let row = |item: &ReviewItem| row(&id, item);
    Section {
        title: Some(section.heading.to_owned()),
        ..piece::section(&id, section.items.iter().map(row).collect())
    }
}

fn row(
    section: &str,
    item: &ReviewItem,
) -> Row {
    let title = item.title.told();
    Row {
        detail: item.text.clone(),
        ..piece::row(&format!("{section}:{title}"), &title)
    }
}

#[cfg(test)]
mod tests {
    use settings::{Record, RecordAction, Records, Review, ReviewAdd, ReviewAsk, ReviewPurpose};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    fn review(version: &str) -> Review {
        let panel = ReviewAdd {
            kind: "Panel",
            names: vec!["Notes".into()],
        };
        let net = ReviewAsk {
            label: "Connect".into(),
            sentence: "It reaches the net.".into(),
        };
        Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Notes".into(),
            version: version.into(),
            author: "Ann".into(),
            host: None,
            adds: vec![panel],
            asks: vec![net],
            tools: Vec::new(),
            commands: Vec::new(),
        }
    }

    fn reviewing() -> Room {
        let notes = Record::new("notes", "Notes").action(RecordAction::text("review", "Review"));
        let backend = backend()
            .with_records("extensions", Records::Ready(vec![notes]))
            .with_review("notes", review("1.0"));
        let mut room = Room::open(backend);
        room.press("root:extensions/open");
        room.press("extensions:notes/review");
        room
    }

    #[test]
    fn an_extension_is_turned_on_after_its_review() {
        for (button, accepted) in [("Turn on", 1), ("Not now", 0)] {
            let mut room = reviewing();
            let page = room.page();
            assert_eq!(page.title, "Turn on Notes?");
            assert_eq!(page.sections.len(), 2);
            room.press(&format!("review:notes/{button}"));
            assert_eq!(room.backend.commands().len(), accepted, "{button}");
            assert_eq!(room.page().id, "extensions", "{button}");
        }
    }

    #[test]
    fn a_review_that_changed_is_read_again() {
        let mut room = reviewing();
        let backend = room.backend.clone();
        let changed = backend.with_review("notes", review("1.1"));
        room.press("review:notes/Turn on");
        assert_eq!(changed.commands(), []);
        let detail = room.page().detail.unwrap_or_default();
        assert!(detail.starts_with(CHANGED), "{detail}");
        room.press("review:notes/Turn on");
        assert_eq!(changed.commands().len(), 1);
    }
}

use std::borrow::Cow;

use crate::model::live::held::{Entities, HostSlot};
use crate::model::live::intents::held_intent::HeldIntent;
use crate::model::live::intents::intent::Intent;
use crate::model::live::intents::placing::Placing;

#[derive(Debug, Default)]
pub(crate) struct IntentBook {
    held: Vec<HeldIntent>,
    issued: u64,
}

impl IntentBook {
    pub(crate) fn hold(
        &mut self,
        intended: (&str, Intent),
        store: &Entities,
    ) -> u64 {
        self.issued += 1;
        self.held
            .push(HeldIntent::sent(self.issued, intended, store));
        self.issued
    }

    pub(crate) fn refuse(
        &mut self,
        ticket: u64,
    ) {
        self.held.retain(|held| held.ticket != ticket);
    }

    pub(crate) fn answer(
        &mut self,
        ticket: u64,
    ) {
        self.held
            .iter_mut()
            .filter(|held| held.ticket == ticket)
            .for_each(HeldIntent::answer);
    }

    pub(crate) fn settle(
        &mut self,
        (host, store): (&str, &Entities),
    ) {
        self.held.retain(|held| !held.is_over((host, store)));
    }

    pub(crate) fn forget_host(
        &mut self,
        host: &str,
    ) {
        self.held.retain(|held| held.host != host);
    }

    pub(crate) fn view<'a>(
        &self,
        slot: &'a HostSlot,
    ) -> Cow<'a, Entities> {
        self.over((&slot.spec.id, &slot.store))
    }

    fn over<'a>(
        &self,
        (host, store): (&str, &'a Entities),
    ) -> Cow<'a, Entities> {
        let mut view = Cow::Borrowed(store);
        for intent in self.on(host) {
            intent.show_on(view.to_mut());
        }
        view
    }

    pub(crate) fn placings(
        &self,
        host: &str,
    ) -> Vec<&Placing> {
        self.on(host).filter_map(Intent::placing).collect()
    }

    fn on(
        &self,
        host: &str,
    ) -> impl Iterator<Item = &Intent> {
        let host = host.to_owned();
        self.held
            .iter()
            .filter(move |held| held.host == host)
            .map(|held| &held.intent)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::store_of;

    fn named(name: &str) -> Intent {
        Intent::ThreadNamed {
            thread: "t".into(),
            name: name.into(),
        }
    }

    fn title(
        book: &IntentBook,
        store: &Entities,
    ) -> String {
        let view = book.over(("local", store));
        view.threads.get("t").unwrap().title.clone()
    }

    type Step = fn(&mut IntentBook, (u64, u64));

    const CASES: [(&str, Step, &str); 6] = [
        ("the last intent wins", |_, _| {}, "Two"),
        (
            "a refused one is gone",
            |book, (_, last)| book.refuse(last),
            "One",
        ),
        (
            "an answered one stays until its record is heard",
            |book, (_, last)| book.answer(last),
            "Two",
        ),
        (
            "another host's records settle nothing",
            |book, (_, last)| {
                book.answer(last);
                book.settle(("elsewhere", &store_of(&[])));
            },
            "Two",
        ),
        (
            "an answered one whose record is gone settles",
            |book, (_, last)| {
                book.answer(last);
                book.settle(("local", &store_of(&[])));
            },
            "One",
        ),
        (
            "a removed host is forgotten",
            |book, _| book.forget_host("local"),
            "Old",
        ),
    ];

    #[test]
    fn the_view_shows_what_is_still_held_and_the_store_is_untouched() {
        let store = store_of(&[("thread", "t", r#"{"thread":"t","title":"Old"}"#)]);
        for (name, step, shown) in CASES {
            let mut book = IntentBook::default();
            let first = book.hold(("local", named("One")), &store);
            let last = book.hold(("local", named("Two")), &store);
            step(&mut book, (first, last));
            assert_eq!(title(&book, &store), shown, "{name}");
            assert_eq!(store.threads.get("t").unwrap().title, "Old", "{name}");
        }
    }

    #[test]
    fn only_a_placed_row_has_a_placing() {
        let store = store_of(&[]);
        let mut book = IntentBook::default();
        let placing = Placing {
            row: "t".into(),
            under: "f".into(),
            parent: "f".into(),
            index: 0,
        };
        let placed = Intent::ThreadPlaced {
            thread: "t".into(),
            placing: placing.clone(),
        };
        book.hold(("local", named("One")), &store);
        book.hold(("local", placed), &store);
        assert_eq!(book.placings("local"), [&placing]);
        assert!(book.placings("elsewhere").is_empty());
    }
}

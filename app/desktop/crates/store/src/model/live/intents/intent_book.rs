use std::borrow::Cow;

use crate::model::live::held::{Entities, HostSlot};
use crate::model::live::intents::held_action::HeldAction;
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
        if let Some(action) = intended.1.action() {
            self.forget(|host, earlier| host == intended.0 && action.replaces(earlier));
        }
        self.issued += 1;
        self.held
            .push(HeldIntent::sent(self.issued, intended, store));
        self.issued
    }

    pub(crate) fn refuse(
        &mut self,
        ticket: u64,
        reason: Option<&str>,
    ) -> bool {
        let sent = self.held.iter_mut().find(|held| held.ticket == ticket);
        let stays = sent
            .zip(reason)
            .is_some_and(|(held, reason)| held.refused_stays(reason));
        if !stays {
            self.held.retain(|held| held.ticket != ticket);
        }
        stays
    }

    pub(crate) fn answer(
        &mut self,
        ticket: u64,
    ) {
        self.held
            .retain(|held| held.ticket != ticket || held.intent.action().is_none());
        self.held
            .iter_mut()
            .filter(|held| held.ticket == ticket)
            .for_each(HeldIntent::answer);
    }

    pub(crate) fn settle(
        &mut self,
        (host, store): (&str, &Entities),
    ) {
        while let Some(at) = self.next_done((host, store)) {
            let done = self.held.remove(at);
            self.held
                .iter_mut()
                .for_each(|held| done.leave_its_frame_to(held, store));
        }
    }

    fn next_done(
        &self,
        (host, store): (&str, &Entities),
    ) -> Option<usize> {
        self.held.iter().enumerate().position(|(at, held)| {
            let mut earlier = self.held.iter().take(at);
            held.is_over((host, store)) && !earlier.any(|earlier| held.waits_for(earlier))
        })
    }

    pub(crate) fn forget(
        &mut self,
        dropped: impl Fn(&str, &HeldAction) -> bool,
    ) {
        self.held.retain(|held| {
            let action = held.intent.action();
            !action.is_some_and(|action| dropped(&held.host, action))
        });
    }

    pub(crate) fn actions(&self) -> impl Iterator<Item = (&str, &HeldAction)> {
        self.held
            .iter()
            .filter_map(|held| Some((held.host.as_str(), held.intent.action()?)))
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
        for intent in self.on(host).filter(|intent| intent.action().is_none()) {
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

    const CASES: [(&str, Step, &str); 7] = [
        ("the last intent wins", |_, _| {}, "Two"),
        (
            "a refused one is gone",
            |book, (_, last)| {
                book.refuse(last, Some("no"));
            },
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
            "a later one that is over waits for the earlier one",
            |book, (_, last)| {
                book.answer(last);
                book.settle(("local", &store_of(&[])));
            },
            "Two",
        ),
        (
            "both over take their edits with them",
            |book, (first, last)| {
                book.answer(last);
                book.answer(first);
                book.settle(("local", &store_of(&[])));
            },
            "Old",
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

    #[derive(Clone, Copy)]
    enum Event {
        Answer(usize),
        Frame(&'static str, usize),
    }

    use Event::{Answer, Frame as Heard};

    const TWO_EDITS: [&[(Event, &str)]; 3] = [
        &[
            (Answer(0), "Two"),
            (Heard("One", 2), "Two"),
            (Answer(1), "Two"),
            (Heard("Two", 3), "Two"),
            (Heard("Later", 4), "Later"),
        ],
        &[
            (Answer(0), "Two"),
            (Answer(1), "Two"),
            (Heard("One", 2), "Two"),
            (Heard("Two", 3), "Two"),
            (Heard("Later", 4), "Later"),
        ],
        &[
            (Heard("Two", 3), "Two"),
            (Answer(1), "Two"),
            (Answer(0), "Two"),
            (Heard("Later", 4), "Later"),
        ],
    ];

    fn titled(
        title: &str,
        version: usize,
    ) -> daemonapi::Frame {
        daemonapi::Frame::decode(&format!(
            r#"{{"t":"entity","scope":"space:p","kind":"thread","id":"t","v":{version},"data":{{"thread":"t","title":"{title}"}}}}"#
        ))
        .unwrap()
    }

    fn happen(
        event: Event,
        (book, store): (&mut IntentBook, &mut Entities),
        tickets: [u64; 2],
    ) {
        match event {
            Answer(edit) => book.answer(tickets[edit]),
            Heard(title, version) => {
                store.apply(titled(title, version));
            },
        }
        book.settle(("local", store));
    }

    fn play(steps: &[(Event, &str)]) {
        let mut store = store_of(&[("thread", "t", r#"{"thread":"t","title":"Old"}"#)]);
        let mut book = IntentBook::default();
        let tickets = ["One", "Two"].map(|name| book.hold(("local", named(name)), &store));
        for (at, (event, shown)) in steps.iter().enumerate() {
            happen(*event, (&mut book, &mut store), tickets);
            assert_eq!(&title(&book, &store), shown, "step {at}");
        }
    }

    #[test]
    fn a_later_edit_of_a_record_never_shows_the_earlier_one_again() {
        for steps in TWO_EDITS {
            play(steps);
        }
    }

    #[derive(Clone, Copy)]
    enum Sent {
        Named(&'static str),
        Moved(&'static str),
    }

    #[derive(Clone, Copy, Debug)]
    enum Beat {
        Accepted(usize),
        Turned(usize),
        Told(&'static str, usize),
    }

    use Beat::{Accepted, Told, Turned};

    type Flash = (
        &'static str,
        [&'static str; 2],
        &'static [(Beat, &'static str)],
    );

    const THERE_AND_BACK: &[(Beat, &str)] = &[
        (Accepted(0), "Old"),
        (Accepted(1), "Old"),
        (Told("New", 2), "Old"),
        (Told("Old", 3), "Old"),
    ];

    const OVERTAKEN: &[(Beat, &str)] = &[
        (Told("New", 2), "Next"),
        (Accepted(1), "Next"),
        (Accepted(0), "Next"),
        (Told("Next", 3), "Next"),
    ];

    const FIRST_REFUSED: &[(Beat, &str)] = &[
        (Accepted(1), "Next"),
        (Turned(0), "Next"),
        (Told("Next", 3), "Next"),
    ];

    const SECOND_REFUSED: &[(Beat, &str)] = &[
        (Turned(1), "New"),
        (Accepted(0), "New"),
        (Told("New", 2), "New"),
    ];

    const FIRST_REFUSED_AFTER_THE_LAST_FRAME: &[(Beat, &str)] = &[
        (Told("Old", 2), "Old"),
        (Accepted(1), "Old"),
        (Turned(0), "Old"),
    ];

    const FLASHES: [Flash; 5] = [
        ("put straight back", ["New", "Old"], THERE_AND_BACK),
        ("overtaken", ["New", "Next"], OVERTAKEN),
        ("the first refused", ["New", "Next"], FIRST_REFUSED),
        ("the second refused", ["New", "Next"], SECOND_REFUSED),
        (
            "refused after the last frame",
            ["New", "Old"],
            FIRST_REFUSED_AFTER_THE_LAST_FRAME,
        ),
    ];

    fn record(
        sent: Sent,
        value: &str,
        version: usize,
    ) -> daemonapi::Frame {
        match sent {
            Sent::Named(..) => titled(value, version),
            Sent::Moved(..) => filed(value, version),
        }
    }

    fn filed(
        folder: &str,
        version: usize,
    ) -> daemonapi::Frame {
        daemonapi::Frame::decode(&format!(
            r#"{{"t":"entity","scope":"space:p","kind":"thread","id":"t","v":{version},"data":{{"thread":"t","folderId":"{folder}"}}}}"#
        ))
        .unwrap()
    }

    fn placed_in(folder: &str) -> Intent {
        let placing = Placing {
            row: "t".into(),
            under: folder.into(),
            parent: folder.into(),
            index: 0,
            following: Vec::new(),
        };
        Intent::ThreadPlaced {
            thread: "t".into(),
            placing,
        }
    }

    fn intent_of(sent: Sent) -> Intent {
        match sent {
            Sent::Named(name) => named(name),
            Sent::Moved(folder) => placed_in(folder),
        }
    }

    fn drawn(
        book: &IntentBook,
        store: &Entities,
        sent: Sent,
    ) -> String {
        let thread = store.threads.get("t").unwrap();
        let placed = book.placings("local").last().copied().cloned();
        let filed = placed.map_or_else(|| thread.folder_id.clone(), |placing| placing.parent);
        match sent {
            Sent::Named(..) => title(book, store),
            Sent::Moved(..) => filed,
        }
    }

    struct Played {
        book: IntentBook,
        store: Entities,
        tickets: [u64; 2],
    }

    impl Played {
        fn of(sent: [Sent; 2]) -> Self {
            let mut store = Entities::default();
            store.apply(record(sent[0], "Old", 1));
            let mut book = IntentBook::default();
            let tickets = sent.map(|sent| book.hold(("local", intent_of(sent)), &store));
            Self {
                book,
                store,
                tickets,
            }
        }

        fn step(
            &mut self,
            step: Beat,
            sent: Sent,
        ) {
            match step {
                Accepted(edit) => self.book.answer(self.tickets[edit]),
                Turned(edit) => self.turn(edit),
                Told(value, version) => self.tell(record(sent, value, version)),
            }
            self.book.settle(("local", &self.store));
        }

        fn turn(
            &mut self,
            edit: usize,
        ) {
            self.book.refuse(self.tickets[edit], Some("no"));
        }

        fn tell(
            &mut self,
            frame: daemonapi::Frame,
        ) {
            self.store.apply(frame);
        }
    }

    fn pairs(values: [&'static str; 2]) -> [[Sent; 2]; 2] {
        let [one, two] = values;
        [
            [Sent::Named(one), Sent::Named(two)],
            [Sent::Moved(one), Sent::Moved(two)],
        ]
    }

    fn played_out(
        sent: [Sent; 2],
        steps: &[(Beat, &str)],
    ) -> (Vec<String>, usize) {
        let mut played = Played::of(sent);
        let shown = steps.iter().map(|(step, _)| {
            played.step(*step, sent[0]);
            drawn(&played.book, &played.store, sent[0])
        });
        let shown = shown.collect();
        (shown, played.book.held.len())
    }

    fn shows_no_flash((name, values, steps): Flash) {
        let wanted: Vec<String> = steps.iter().map(|(_, shown)| (*shown).to_owned()).collect();
        let found = pairs(values).map(|sent| played_out(sent, steps));
        assert_eq!(found, [(wanted.clone(), 0), (wanted, 0)], "{name}");
    }

    #[test]
    fn the_newest_edit_is_drawn_until_the_record_caught_up_with_it() {
        FLASHES.into_iter().for_each(shows_no_flash);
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
            following: Vec::new(),
        };
        let placed = Intent::ThreadPlaced {
            thread: "t".into(),
            placing: placing.clone(),
        };
        book.hold(("local", named("One")), &store);
        book.hold(("local", placed), &store);
        assert_eq!(book.placings("local"), [&placing]);
        assert_eq!(book.placings("elsewhere").len(), 0);
    }
}

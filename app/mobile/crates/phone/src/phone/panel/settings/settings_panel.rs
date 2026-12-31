use std::cell::RefCell;
use std::rc::Rc;

use settings::{Change, Subscription};
use sheet::{Answer, Request, Sheet};
use store::Outcome;

use crate::phone::panel::settings::opened::Opened;
use crate::phone::panel::settings::opening::Opening;
use crate::phone::panel::settings::settings_event::SettingsEvent;
use crate::phone::panel::settings::settings_source::SettingsSource;
use crate::phone::swift::said::problem::problem;
use crate::phone::swift::voice::Voice;

const SHEET: &str = "settings";
const NOT_OPENED: &str = "Settings could not open";

pub struct SettingsPanel {
    source: SettingsSource,
    voice: Rc<dyn Voice>,
    news: Rc<RefCell<Vec<Change>>>,
    opened: Option<Opened>,
    _heard: Subscription,
}

impl SettingsPanel {
    #[must_use]
    pub fn new(
        source: SettingsSource,
        voice: Rc<dyn Voice>,
    ) -> Self {
        let news = Rc::<RefCell<Vec<Change>>>::default();
        let heard = Rc::clone(&news);
        let listener = move |change: &Change| heard.borrow_mut().push(change.clone());
        let heard = source.settings.subscribe(Rc::new(listener));
        Self {
            source,
            voice,
            news,
            opened: None,
            _heard: heard,
        }
    }

    #[must_use]
    pub fn is_open(&self) -> bool {
        self.opened.is_some()
    }

    pub fn open(
        &mut self,
        opening: Opening,
    ) {
        let opened = match (self.source.schema)() {
            Ok(schema) => Opened::new(schema, opening, &self.source),
            Err(error) => {
                let said = problem((NOT_OPENED, &error.to_string()));
                return self.voice.say(&said);
            },
        };
        self.news.borrow_mut().clear();
        self.voice.say(&Request::Show {
            id: SHEET.to_owned(),
            sheet: Sheet::Settings(opened.sheet().clone()),
        });
        self.opened = Some(opened);
    }

    pub fn close(&mut self) {
        if self.opened.take().is_some() {
            let id = SHEET.to_owned();
            self.voice.say(&Request::Close { id });
        }
    }

    pub fn hear(
        &mut self,
        answer: &Answer,
    ) -> Option<SettingsEvent> {
        let opened = self.opened.as_mut()?;
        if matches!(answer, Answer::Closed { id } if id == SHEET) {
            self.opened = None;
            return Some(SettingsEvent::Closed);
        }
        let event = opened.hear(answer, &self.source);
        if event.is_some() {
            self.close();
            return event;
        }
        self.follow();
        None
    }

    pub fn follow(&mut self) {
        let news = self.news.take();
        let Some(opened) = self.opened.as_mut() else {
            return;
        };
        for request in opened.follow(&news, (SHEET, &self.source)) {
            self.voice.say(&request);
        }
    }

    pub fn hear_outcome(
        &mut self,
        outcome: &Outcome,
    ) -> bool {
        let Some(opened) = self.opened.as_mut() else {
            return false;
        };
        let Outcome::Answered { asked, then } = outcome else {
            return false;
        };
        let (Outcome::Failed(reason) | Outcome::Refused { reason, .. }) = &**then else {
            return false;
        };
        if !opened.takes_the_failure(asked, reason) {
            return false;
        }
        self.follow();
        true
    }
}

impl std::fmt::Debug for SettingsPanel {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("SettingsPanel")
            .field("is_open", &self.is_open())
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use settings::{Key, Read as _, Write as _};
    use sheet::Value;
    use store::Asked;

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    fn choice(choice: &str) -> Value {
        Value::Choice {
            choice: choice.into(),
        }
    }

    #[test]
    fn a_closed_sheet_hears_nothing() {
        let cases = [
            Answer::Press {
                id: "root:host/open".into(),
            },
            Answer::Set {
                id: "root:mode/open".into(),
                value: choice("dark"),
            },
            Answer::PickEntry {
                menu: "hosts:box".into(),
                entry: "hosts:box/reconnect".into(),
            },
            Answer::MoveRow {
                section: "agents".into(),
                row: "agents:first".into(),
                to: 0,
            },
            Answer::LeavePage {
                page: "hosts".into(),
            },
            Answer::PressButton {
                alert: "settings-question".into(),
                button: "yes".into(),
                text: None,
            },
            Answer::Closed { id: SHEET.into() },
        ];
        let mut room = Room::open(backend());
        let closed = Answer::Closed { id: SHEET.into() };
        assert_eq!(room.panel.hear(&closed), Some(SettingsEvent::Closed));
        let before = room.times_said();
        for answer in cases {
            assert_eq!(room.panel.hear(&answer), None, "{answer:?}");
        }
        assert_eq!(room.times_said(), before);
        assert_eq!(room.backend.commands(), []);
        assert_eq!(room.backend.snapshot(), backend().snapshot());
    }

    #[test]
    fn a_value_that_changes_elsewhere_changes_here_once() {
        let mut room = Room::open(backend());
        room.press("root:appearance/open");
        let before = room.times_said();
        room.backend
            .set(&Key::new("uiFontSize"), 20.0.into())
            .unwrap();
        room.panel.follow();
        room.panel.follow();
        assert_eq!(room.times_said(), before + 1);
        let row = room.row("row:uiFontSize");
        assert!(matches!(row.controls[0], sheet::Control::Number { value, .. } if value > 19.0));
    }

    #[test]
    fn a_refusal_of_the_computer_stands_in_the_row_that_asked() {
        let refused = || Outcome::Refused {
            title: "Not now".into(),
            reason: "The computer is busy.".into(),
        };
        let asked = || Asked::Setting(Key::new("defaultPermissionLevel"));
        let mut room = Room::open(backend());
        room.press("root:providers/open");
        room.set("row:defaultPermissionLevel/value", choice("trusted"));
        assert!(!room.panel.hear_outcome(&refused()), "of another command");
        let noted = Outcome::Noted("Done".into()).answering(asked());
        assert!(!room.panel.hear_outcome(&noted));
        assert!(room.panel.hear_outcome(&refused().answering(asked())));
        let row = room.row("row:defaultPermissionLevel");
        assert_eq!(row.detail.as_deref(), Some("The computer is busy."));
    }

    #[test]
    fn a_failure_whose_row_is_not_shown_is_left_to_the_app() {
        type Step = fn(&mut Room);
        const AWAY: [Step; 2] = [
            |_| {},
            |room| {
                room.press("root:host/open");
                room.press("hosts:box/reconnect");
                let page = "hosts".into();
                room.panel.hear(&Answer::LeavePage { page });
            },
        ];
        let failed = Outcome::Failed("No answer".into());
        let failed = failed.answering(Asked::record("hosts", "box"));
        for (at, step) in AWAY.into_iter().enumerate() {
            let mut room = Room::open(backend());
            step(&mut room);
            assert!(!room.panel.hear_outcome(&failed), "step {at}");
        }
    }

    #[test]
    fn the_theme_takes_the_place_of_the_settings() {
        let mut room = Room::open(backend());
        assert_eq!(room.press("root:theme/open"), Some(SettingsEvent::Theme));
        assert!(room.is_closed());
        assert!(!room.panel.is_open());
    }
}

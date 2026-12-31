mod act;
pub(super) mod deed;
pub(super) mod place;
mod question;
pub(super) mod record_name;
pub(super) mod trouble;

use std::collections::BTreeMap;

use chord::Primary;
use settings::{AGENT_RECORDS, Change, RecordCommand, Schema, State};
use sheet::{Alert, Answer, Request, Settings, Sheet};

use crate::phone::panel::settings::draw;
use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::place::Place;
use crate::phone::panel::settings::opened::record_name::RecordName;
use crate::phone::panel::settings::opened::trouble::Trouble;
use crate::phone::panel::settings::opening::Opening;
use crate::phone::panel::settings::settings_event::SettingsEvent;
use crate::phone::panel::settings::settings_source::SettingsSource;

pub(super) struct Opened {
    state: State,
    opening: Opening,
    path: Vec<Place>,
    touched: Option<String>,
    trouble: Option<Trouble>,
    renamed: Option<(RecordName, String)>,
    offers: BTreeMap<String, (String, Deed)>,
    shown: Settings,
    asked: Option<Alert>,
}

impl Opened {
    pub(super) fn new(
        schema: Schema,
        opening: Opening,
        source: &SettingsSource,
    ) -> Self {
        let snapshot = source.settings.snapshot().on(opening.client.clone());
        let state = State::new(schema, snapshot, None, Primary::Platform);
        let path = opening.page.clone().map(Place::Page);
        let mut opened = Self {
            state,
            opening,
            path: path.into_iter().collect(),
            touched: None,
            trouble: None,
            renamed: None,
            offers: BTreeMap::new(),
            shown: Settings { pages: Vec::new() },
            asked: None,
        };
        opened.go_to_the_host(source);
        opened
            .state
            .follow_agents(&source.records.records(AGENT_RECORDS));
        opened.keep_what_is_there(source);
        opened.draw(source);
        opened
    }

    fn go_to_the_host(
        &mut self,
        source: &SettingsSource,
    ) {
        let host = self.opening.host.as_deref();
        let chosen = host.and_then(|host| self.state.choose_engine_host(host));
        if let Some(chosen) = chosen {
            self.perform(chosen, source);
        }
        self.pass_on(&Change::EngineHost, source);
    }

    pub(super) fn sheet(&self) -> &Settings {
        &self.shown
    }

    pub(super) fn hear(
        &mut self,
        answer: &Answer,
        source: &SettingsSource,
    ) -> Option<SettingsEvent> {
        match answer {
            Answer::Press { id } | Answer::PickEntry { entry: id, .. } => self.press(id, source),
            Answer::Set { id, value } => self.set(id, value, source),
            Answer::MoveRow { row, to, .. } => self.carry(row, *to, source),
            Answer::LeavePage { page } => self.leave(page),
            Answer::PressButton {
                alert,
                button,
                text,
            } if alert == question::ID => {
                let effect = self.decide(button, text.as_deref());
                self.run(effect, source)
            },
            _ => None,
        }
    }

    fn carry(
        &mut self,
        row: &str,
        to: u32,
        source: &SettingsSource,
    ) -> Option<SettingsEvent> {
        let Deed::Carry(name) = self.touch(row)? else {
            return None;
        };
        let to = usize::try_from(to).ok()?;
        self.run(Some(name.told(RecordCommand::Move { to })), source)
    }

    fn leave(
        &mut self,
        page: &str,
    ) -> Option<SettingsEvent> {
        let left = self.path.iter().position(|place| place.id() == page)?;
        self.path.truncate(left);
        None
    }

    pub(super) fn waits_for_an_answer(&self) -> bool {
        self.touched.is_some()
    }

    pub(super) fn refuse(
        &mut self,
        reason: &str,
    ) {
        self.trouble = self.touched.clone().map(|row| Trouble {
            row,
            reason: reason.to_owned(),
        });
    }

    pub(super) fn follow(
        &mut self,
        news: &[Change],
        (id, source): (&str, &SettingsSource),
    ) -> Vec<Request> {
        for change in news {
            self.pass_on(change, source);
        }
        self.keep_what_is_there(source);
        let before = self.shown.clone();
        self.draw(source);
        let sheet = (before != self.shown).then(|| Request::Change {
            id: id.to_owned(),
            sheet: Sheet::Settings(self.shown.clone()),
        });
        let question = self.question();
        let is_new = question != self.asked;
        self.asked.clone_from(&question);
        let alert = question.filter(|_| is_new).map(Request::Alert);
        sheet.into_iter().chain(alert).collect()
    }

    fn pass_on(
        &mut self,
        change: &Change,
        source: &SettingsSource,
    ) {
        let backends = (source.settings.as_ref(), source.records.as_ref());
        self.state.follow(change, backends, || schema(source));
    }

    fn draw(
        &mut self,
        source: &SettingsSource,
    ) {
        let mut drawing = Drawing {
            state: &self.state,
            source,
            opening: &self.opening,
            trouble: self.trouble.as_ref(),
            offers: BTreeMap::new(),
        };
        let pages = draw::pages(&mut drawing, &self.path);
        self.offers = drawing.offers;
        self.shown = Settings { pages };
    }
}

fn schema(source: &SettingsSource) -> Option<Schema> {
    (source.schema)()
        .inspect_err(|error| tracing::error!(%error, "the settings keep the pages they had"))
        .ok()
}

#[cfg(test)]
mod tests {
    use settings::{Client, Read as _};

    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn a_page_that_is_left_takes_those_behind_it() {
        let mut room = Room::open(backend());
        room.press("root:host/open");
        assert_eq!(room.sheet().pages.len(), 2);
        for (page, left) in [("nobody", 2), ("hosts", 1), ("hosts", 1)] {
            let page = page.to_owned();
            room.panel.hear(&sheet::Answer::LeavePage { page });
            assert_eq!(room.sheet().pages.len(), left);
        }
    }

    #[test]
    fn the_sheet_opens_on_the_host_the_app_shows() {
        let backend = backend();
        settings::Write::choose_engine_host(&backend, "box").unwrap();
        let client = Client::Touch { shortcuts: vec![] };
        let room = Room::open_on(client, backend);
        let snapshot = format!("{:?}", room.backend.snapshot());
        assert!(snapshot.contains(r#"engine_host: "studio""#), "{snapshot}");
    }
}

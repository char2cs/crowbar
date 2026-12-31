use settings::{
    ADD_HOST, DialogRequested, Effect, Key, LookChoice, RecordCommand, Review, Row, ShownReview,
};
use sheet::Value;

use crate::phone::panel::settings::draw::mode::mode_named;
use crate::phone::panel::settings::opened::Opened;
use crate::phone::panel::settings::opened::deed::Deed;
use crate::phone::panel::settings::opened::place::Place;
use crate::phone::panel::settings::settings_event::SettingsEvent;
use crate::phone::panel::settings::settings_source::SettingsSource;

const JOINT: &str = ", ";

impl Opened {
    pub(super) fn touch(
        &mut self,
        id: &str,
    ) -> Option<Deed> {
        let (row, deed) = self.offers.get(id)?.clone();
        self.touched = Some(row);
        self.trouble = None;
        Some(deed)
    }

    pub(super) fn press(
        &mut self,
        id: &str,
        source: &SettingsSource,
    ) -> Option<SettingsEvent> {
        match self.touch(id)? {
            Deed::Leave(event) => return Some(event),
            Deed::Go(place) => self.path.push(place),
            Deed::Back => self.path.truncate(self.path.len().saturating_sub(1)),
            Deed::Rename(name, before) => self.renamed = Some((name, before)),
            deed => {
                let effect = self.pressed(deed, source);
                return self.run(effect, source);
            },
        }
        None
    }

    fn pressed(
        &mut self,
        deed: Deed,
        source: &SettingsSource,
    ) -> Option<Effect> {
        match deed {
            Deed::Button(spec) => self.state.press_button(&spec),
            Deed::Reset(row) => self.state.reset(&row),
            Deed::ClearChord(command) => self.state.clear_chord(&command),
            Deed::Run(name, action) => {
                let id = action.id().to_owned();
                let effect = name.told(RecordCommand::Run { action: id });
                self.state.confirm_or_run(action.confirmation(), effect)
            },
            Deed::Retry(list) => Some(Effect::Record {
                source: list,
                record: String::new(),
                command: RecordCommand::Refresh,
            }),
            Deed::Accept(extension, seen) => self.accept((&extension, &seen), source),
            _ => None,
        }
    }

    fn accept(
        &mut self,
        (extension, seen): (&str, &Review),
        source: &SettingsSource,
    ) -> Option<Effect> {
        if source.records.review(extension).as_ref() != Some(seen) {
            return None;
        }
        self.path.pop();
        Some(seen.accepted(extension))
    }

    pub(super) fn set(
        &mut self,
        id: &str,
        value: &Value,
        source: &SettingsSource,
    ) -> Option<SettingsEvent> {
        let effect = match (self.touch(id)?, value) {
            (Deed::Row(row), value) => self.write(&row, value),
            (Deed::Mode, Value::Choice { choice }) => {
                let mode = mode_named(choice)?.name();
                Some(Effect::Write(Key::new(LookChoice::MODE), mode.into()))
            },
            (Deed::Flag(name, flag), Value::Switch { on }) => {
                Some(name.told(RecordCommand::SetFlag { flag, on: *on }))
            },
            _ => None,
        };
        self.run(effect, source)
    }

    fn write(
        &mut self,
        row: &Row,
        value: &Value,
    ) -> Option<Effect> {
        match value {
            Value::Switch { on } if self.state.switch_on(row) == *on => None,
            Value::Switch { .. } => self.state.toggle(row),
            Value::Choice { choice } => {
                let listed = self.state.choices(row);
                let index = listed.iter().position(|listed| listed.value() == choice)?;
                self.state.choose(row, index)
            },
            Value::Number { number } => self.write_text(row, &number.to_string()),
            Value::Text { text } => self.write_text(row, text),
            Value::Texts { texts } => self.write_text(row, &texts.join(JOINT)),
        }
    }

    fn write_text(
        &mut self,
        row: &Row,
        text: &str,
    ) -> Option<Effect> {
        self.state.edit(row, text);
        if self.state.issue(row).is_some() {
            let reason = self.state.description(row).map(str::to_owned);
            self.refuse(&reason.unwrap_or_default());
        }
        self.state.commit(row)
    }

    pub(super) fn run(
        &mut self,
        effect: Option<Effect>,
        source: &SettingsSource,
    ) -> Option<SettingsEvent> {
        let effect = effect?;
        if matches!(&effect, Effect::Invoke(id) if id == ADD_HOST) {
            return Some(SettingsEvent::AddHost);
        }
        if let Some(asked) = DialogRequested::of(&effect) {
            self.ask_for(asked, source);
            return None;
        }
        self.perform(effect, source);
        None
    }

    pub(super) fn perform(
        &mut self,
        effect: Effect,
        source: &SettingsSource,
    ) {
        let backends = (source.settings.as_ref(), source.records.as_ref());
        match self.state.perform(effect, backends) {
            Some(reason) => self.refuse(&reason),
            None => self.asker.clone_from(&self.touched),
        }
    }

    fn ask_for(
        &mut self,
        asked: DialogRequested,
        source: &SettingsSource,
    ) {
        let extension = match asked {
            DialogRequested::Permissions(extension) => {
                return self.path.push(Place::Permissions(extension));
            },
            DialogRequested::Review(extension) => extension,
        };
        let Some(review) = source.records.review(&extension) else {
            return self.refuse(&format!("{extension} can no longer be reviewed."));
        };
        let shown = ShownReview::new(review);
        self.path.push(Place::Review { extension, shown });
    }

    pub(super) fn keep_what_is_there(
        &mut self,
        source: &SettingsSource,
    ) {
        let kept = std::mem::take(&mut self.path).into_iter();
        self.path = kept.map_while(|place| self.kept(place, source)).collect();
    }

    fn kept(
        &self,
        place: Place,
        source: &SettingsSource,
    ) -> Option<Place> {
        match place {
            Place::Page(page) => {
                self.state.visible_page(&page)?;
                Some(Place::Page(page))
            },
            Place::Permissions(extension) => {
                source.records.permissions(&extension)?;
                Some(Place::Permissions(extension))
            },
            Place::Review {
                extension,
                mut shown,
            } => {
                shown.follow(source.records.review(&extension)?);
                Some(Place::Review { extension, shown })
            },
        }
    }
}

#[cfg(test)]
mod tests {
    use settings::{Key, Read as _};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn what_is_refused_keeps_its_value_and_says_why_until_the_next_touch() {
        let mut room = Room::open(backend());
        room.press("root:appearance/open");
        room.backend.refuse_writes();
        room.set("row:uiFontSize/value", Value::Number { number: 20.0 });
        assert_eq!(room.backend.get(&Key::new("uiFontSize")), None);
        let row = room.row("row:uiFontSize");
        assert_eq!(row.tone, sheet::Tone::Error);
        assert!(row.detail.unwrap_or_default().contains("UI Font Size"));
        assert!(matches!(row.controls[0], sheet::Control::Number { value, .. } if value < 20.0));
        room.press("nobody");
        assert_eq!(room.row("row:uiFontSize").tone, sheet::Tone::Error);
        room.set("row:iconTheme/value", Value::Switch { on: true });
        assert_eq!(room.row("row:uiFontSize").tone, sheet::Tone::Neutral);
    }

    #[test]
    fn adding_a_host_closes_the_sheet() {
        let mut room = Room::open(backend());
        room.press("root:host/open");
        let add = room.page().buttons.remove(0);
        assert_eq!(add.title, "Add host");
        assert_eq!(room.press(&add.id), Some(SettingsEvent::AddHost));
        assert!(room.is_closed());
        assert_eq!(room.backend.invoked(), Vec::<String>::new());
    }
}

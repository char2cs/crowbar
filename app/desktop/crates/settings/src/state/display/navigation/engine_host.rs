use crate::schema::Page;
use crate::schema::PageGroup;
use crate::schema::Row;
use crate::schema::Storage;
use crate::state::State;
use crate::state::edit::Effect;
use crate::values::EngineHost;
use crate::values::Key;
use crate::values::Snapshot;

const THIS_APP: &str = "This app";

impl State {
    pub fn engine_host(&self) -> Option<&EngineHost> {
        self.engine_hosts
            .iter()
            .find(|host| host.id == self.engine_chosen)
    }

    pub fn engine_hosts(&self) -> &[EngineHost] {
        &self.engine_hosts
    }

    #[must_use]
    pub fn engine_line(
        &self,
        page: &Page,
    ) -> Option<String> {
        let host = self.engine_host()?;
        let is_engine = page.group() == PageGroup::Engine;
        is_engine.then(|| format!("Engine \u{b7} {}", host.name))
    }

    #[must_use]
    pub fn storage_line(
        &self,
        page: &Page,
        row: &Row,
    ) -> Option<String> {
        match page.stored_elsewhere(row)? {
            Storage::App => Some(THIS_APP.to_owned()),
            Storage::Host => Some(format!("on {}", self.engine_host()?.name)),
        }
    }

    #[must_use]
    pub fn unanswered_line(
        &self,
        row: &Row,
    ) -> Option<String> {
        let host = self.engine_host()?;
        let is_unread = self.is_unread(row);
        is_unread.then(|| format!("{} has not answered yet.", host.name))
    }

    pub fn choose_engine_host(
        &self,
        id: &str,
    ) -> Option<Effect> {
        (id != self.engine_chosen).then(|| Effect::ChooseEngineHost(id.to_owned()))
    }

    pub fn follow_engine_host(
        &mut self,
        snapshot: Snapshot,
    ) {
        let moved = self.engine_chosen != snapshot.engine_host;
        self.engine_hosts = snapshot.engine_hosts;
        self.engine_chosen = snapshot.engine_host;
        if !moved {
            return;
        }
        let held: Vec<Key> = self
            .schema
            .rows()
            .filter(|row| row.is_host_stored())
            .map(|row| row.key().clone())
            .collect();
        for key in held {
            let now = snapshot.values.get(&key).cloned();
            self.document.replace(&key, now);
        }
        self.refresh();
    }
}

#[cfg(test)]
mod tests {
    use chord::Primary;

    use super::*;
    use crate::schema::PageId;
    use crate::schema::catalog::default_schema;
    use crate::values::{Value, Values};

    fn host(id: &str) -> EngineHost {
        EngineHost {
            id: id.to_owned(),
            name: id.to_uppercase(),
        }
    }

    fn snapshot(
        values: Values,
        chosen: &str,
    ) -> Snapshot {
        Snapshot::new(values).with_engine_hosts(vec![host("local"), host("box")], chosen)
    }

    fn state() -> State {
        let held = Values::default()
            .with("deviceListenAddress", "0.0.0.0:1")
            .with("tabSize", 4.0);
        State::new(
            default_schema().unwrap(),
            snapshot(held, "local"),
            None,
            Primary::Control,
        )
    }

    fn address(state: &State) -> Option<&Value> {
        state.document.value(&Key::new("deviceListenAddress"))
    }

    #[test]
    fn only_another_host_is_chosen() {
        const CASES: &[(&str, bool)] = &[("local", false), ("box", true)];
        for &(id, moves) in CASES {
            assert_eq!(state().choose_engine_host(id).is_some(), moves, "{id}");
        }
        assert_eq!(state().engine_hosts().len(), 2);
        assert_eq!(
            state().engine_host().map(|host| host.name.as_str()),
            Some("LOCAL")
        );
    }

    #[test]
    fn another_host_drops_what_the_previous_one_held_and_keeps_the_rest() {
        let mut state = state();
        state.follow_engine_host(snapshot(Values::default(), "local"));
        assert!(address(&state).is_some(), "the same host keeps its values");
        state.follow_engine_host(snapshot(Values::default(), "box"));
        assert_eq!(address(&state), None);
        assert!(state.document.value(&Key::new("tabSize")).is_some());
        assert_eq!(
            state.engine_host().map(|host| host.id.as_str()),
            Some("box")
        );
    }

    #[test]
    fn a_page_says_whose_settings_it_holds() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("general", None),
            ("keybindings", None),
            ("hosts", None),
            ("providers", Some("Engine \u{b7} BOX")),
            ("extensions", None),
        ];
        let state = on_the_box(Values::default());
        for &(id, line) in CASES {
            let page = state.visible_page(&PageId::from(id)).expect(id);
            assert_eq!(state.engine_line(page).as_deref(), line, "{id}");
        }
    }

    #[test]
    fn a_row_of_the_host_says_so_until_it_is_read() {
        let level = Key::new("defaultPermissionLevel");
        let read = Values::default().with("defaultPermissionLevel", "guarded");
        let cases = [
            (Values::default(), Some("BOX has not answered yet.")),
            (read, None),
        ];
        for (values, line) in cases {
            let state = on_the_box(values);
            let row = state.schema().rows().find(|row| row.key() == &level);
            let said = row.and_then(|row| state.unanswered_line(row));
            assert_eq!(said.as_deref(), line);
        }
    }

    fn on_the_box(values: Values) -> State {
        let snapshot = snapshot(values, "box");
        State::new(default_schema().unwrap(), snapshot, None, Primary::Control)
    }
}

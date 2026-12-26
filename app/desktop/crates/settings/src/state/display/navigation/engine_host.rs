use crate::state::State;
use crate::state::edit::Effect;
use crate::values::EngineHost;
use crate::values::Key;
use crate::values::Snapshot;

impl State {
    pub fn engine_host(&self) -> Option<&EngineHost> {
        self.engine_hosts
            .iter()
            .find(|host| host.id == self.engine_chosen)
    }

    pub fn engine_hosts(&self) -> &[EngineHost] {
        &self.engine_hosts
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
}

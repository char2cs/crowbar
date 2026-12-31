use crate::state::Effect;
use crate::state::State;
use crate::state::records::RecordBackend;
use crate::values::Backend;
use crate::values::Error;
use crate::values::Key;
use crate::values::Value;

impl State {
    pub fn perform(
        &mut self,
        effect: Effect,
        (settings, records): (&dyn Backend, &dyn RecordBackend),
    ) -> Option<String> {
        let done = match effect {
            Effect::Write(key, value) => return self.save(&key, value, settings),
            Effect::ChooseEngineHost(id) => settings.choose_engine_host(&id),
            Effect::Invoke(id) => settings.invoke(&id),
            Effect::Record {
                source,
                record,
                command,
            } => records.apply(&source, &record, command),
        };
        done.err().map(|error: Error| error.to_string())
    }

    fn save(
        &mut self,
        key: &Key,
        value: Value,
        settings: &dyn Backend,
    ) -> Option<String> {
        let Err(error) = settings.set(key, value) else {
            self.acknowledged(key);
            return None;
        };
        self.write_failed(key);
        Some(format!("Could not save {}. {error}", self.label_of(key)))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::{FakeBackend, RecordCommand};
    use crate::state::test_support::{engine_row, state};
    use crate::values::{Read as _, Snapshot, Values};

    fn record(command: RecordCommand) -> Effect {
        Effect::Record {
            source: "hosts".to_owned(),
            record: "box".to_owned(),
            command,
        }
    }

    #[test]
    fn every_effect_reaches_the_backend_that_carries_it_out() {
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        let mut state = state();
        let write = state.choose(&engine_row(), 1).expect("a choice");
        let effects = [
            write,
            Effect::Invoke("hosts.add".to_owned()),
            Effect::ChooseEngineHost("box".to_owned()),
            record(RecordCommand::Refresh),
        ];
        for effect in effects {
            assert_eq!(state.perform(effect, (&backend, &backend)), None);
        }
        let stored = backend.get(&Key::new("engine"));
        assert_eq!(stored, Some(Value::Text("custom".to_owned())));
        assert_eq!(backend.invoked(), ["hosts.add"]);
        assert_eq!(backend.snapshot().engine_host, "box");
        assert_eq!(backend.commands().len(), 1);
    }

    #[test]
    fn a_refused_write_says_which_row_and_brings_the_old_value_back() {
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        backend.refuse_writes();
        let mut state = state();
        let write = state.choose(&engine_row(), 1).expect("a choice");
        let said = state.perform(write, (&backend, &backend));
        assert!(said.is_some_and(|said| said.starts_with("Could not save Search Engine.")));
        assert_eq!(state.selected_index(&engine_row()), Some(0));
    }
}

use crate::schema::Schema;
use crate::schema::catalog::AGENT_RECORDS;
use crate::state::State;
use crate::state::records::RecordBackend;
use crate::values::Backend;
use crate::values::Change;

impl State {
    pub fn follow(
        &mut self,
        change: &Change,
        (settings, records): (&dyn Backend, &dyn RecordBackend),
        schema: impl FnOnce() -> Option<Schema>,
    ) {
        match change {
            Change::Setting(key, value) => self.remote_changed(key, value.clone()),
            Change::Cleared(key) => self.remote_cleared(key),
            Change::EngineHost => self.follow_engine_host(settings.snapshot()),
            Change::Extensions => self.follow_new_schema(schema()),
            Change::Records(source) if source == AGENT_RECORDS => {
                self.follow_agents(&records.records(AGENT_RECORDS));
            },
            Change::Records(_) => {},
        }
    }

    fn follow_new_schema(
        &mut self,
        schema: Option<Schema>,
    ) {
        if let Some(schema) = schema {
            self.follow_schema(schema);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::FakeBackend;
    use crate::state::test_support::{engine_row, state};
    use crate::values::{Key, Snapshot, Value, Values};

    #[test]
    fn a_change_elsewhere_is_the_value_here() {
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        let mut state = state();
        let key = Key::new("engine");
        let changes = [
            (
                Change::Setting(key.clone(), Value::Text("custom".to_owned())),
                Some(1),
            ),
            (Change::Records("sessions".to_owned()), Some(1)),
            (Change::Cleared(key), Some(0)),
        ];
        for (change, chosen) in changes {
            state.follow(&change, (&backend, &backend), || None);
            assert_eq!(state.selected_index(&engine_row()), chosen, "{change:?}");
        }
    }

    #[test]
    fn other_extensions_bring_another_schema() {
        let backend = FakeBackend::new(Snapshot::new(Values::default()));
        let mut state = state();
        let empty = Schema::new(Vec::new()).ok();
        state.follow(&Change::Extensions, (&backend, &backend), || None);
        assert_eq!(state.visible_pages().len(), 3);
        state.follow(&Change::Extensions, (&backend, &backend), || empty);
        assert_eq!(state.visible_pages(), Vec::<&crate::schema::Page>::new());
    }
}

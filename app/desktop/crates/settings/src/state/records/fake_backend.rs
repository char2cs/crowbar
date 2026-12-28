mod record_backend;
mod state;
mod values;

use std::cell::RefCell;
use std::rc::Rc;

use crate::schema::CardSource;
use crate::state::records::Card;
use crate::state::records::PermissionSheet;
use crate::state::records::RecordCommand;
use crate::state::records::Records;
use crate::state::records::Review;
use crate::state::records::fake_backend::state::State;
use crate::values::Change;
use crate::values::Key;
use crate::values::Listener;
use crate::values::Snapshot;
use crate::values::Value;

#[derive(Clone, Default)]
pub struct FakeBackend {
    pub(crate) state: Rc<RefCell<State>>,
}

impl FakeBackend {
    pub fn new(snapshot: Snapshot) -> Self {
        let state = State {
            snapshot,
            ..State::default()
        };
        Self {
            state: Rc::new(RefCell::new(state)),
        }
    }

    #[must_use]
    pub fn with_records(
        self,
        source: &str,
        records: Records,
    ) -> Self {
        self.state
            .borrow_mut()
            .records
            .insert(source.to_owned(), records);
        self
    }

    #[must_use]
    pub fn with_review(
        self,
        extension: &str,
        review: Review,
    ) -> Self {
        self.state
            .borrow_mut()
            .reviews
            .insert(extension.to_owned(), review);
        self
    }

    #[must_use]
    pub fn with_cards(
        self,
        source: CardSource,
        cards: Vec<Card>,
    ) -> Self {
        self.state.borrow_mut().cards.insert(source, cards);
        self
    }

    #[must_use]
    pub fn with_permissions(
        self,
        extension: &str,
        sheet: PermissionSheet,
    ) -> Self {
        self.state
            .borrow_mut()
            .permissions
            .insert(extension.to_owned(), sheet);
        self
    }

    pub fn uninstall(
        &self,
        extension: &str,
    ) {
        self.state.borrow_mut().permissions.remove(extension);
        self.notify(&Change::Extensions);
    }

    pub fn refuse_writes(&self) {
        self.state.borrow_mut().refusing = true;
    }

    pub fn invoked(&self) -> Vec<String> {
        self.state.borrow().invoked.clone()
    }

    pub fn commands(&self) -> Vec<(String, String, RecordCommand)> {
        self.state.borrow().commands.clone()
    }

    pub fn publish(
        &self,
        key: &Key,
        value: Value,
    ) {
        self.state
            .borrow_mut()
            .snapshot
            .values
            .set(key.clone(), value.clone());
        self.notify(&Change::Setting(key.clone(), value));
    }

    pub fn withdraw(
        &self,
        key: &Key,
    ) {
        self.state.borrow_mut().snapshot.values.remove(key);
        self.notify(&Change::Cleared(key.clone()));
    }

    pub fn notify(
        &self,
        change: &Change,
    ) {
        let listeners: Vec<Listener> = self.state.borrow().listeners.values().cloned().collect();
        for listener in listeners {
            listener(change);
        }
    }
}

impl std::fmt::Debug for FakeBackend {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("FakeBackend")
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::RecordBackend as _;
    use crate::values::Write as _;

    #[test]
    fn actions_and_record_commands_are_logged_in_order() {
        let backend = FakeBackend::default();
        backend.invoke("hosts.add").unwrap();
        backend
            .apply("hosts", "box", RecordCommand::Refresh)
            .unwrap();
        assert_eq!(backend.invoked(), ["hosts.add"]);
        let logged = ("hosts".to_owned(), "box".to_owned(), RecordCommand::Refresh);
        assert_eq!(backend.commands(), [logged]);
    }
}

use std::rc::Rc;

use crate::records::fake_backend::FakeBackend;
use crate::values::Change;
use crate::values::Error;
use crate::values::Key;
use crate::values::Read;
use crate::values::Snapshot;
use crate::values::Subscription;
use crate::values::Value;
use crate::values::Write;
use crate::values::{Follow, Listener};

const REFUSAL_REASON: &str = "the fake backend is refusing writes";

fn refusal(key: &Key) -> Error {
    Error::Rejected {
        key: key.clone(),
        reason: REFUSAL_REASON.to_owned(),
    }
}

impl Read for FakeBackend {
    fn snapshot(&self) -> Snapshot {
        self.state.borrow().snapshot.clone()
    }

    fn get(
        &self,
        key: &Key,
    ) -> Option<Value> {
        self.state.borrow().snapshot.values.get(key).cloned()
    }
}

impl Write for FakeBackend {
    fn set(
        &self,
        key: &Key,
        value: Value,
    ) -> Result<(), Error> {
        if self.state.borrow().refusing {
            return Err(refusal(key));
        }
        self.publish(key, value);
        Ok(())
    }

    fn invoke(
        &self,
        id: &str,
    ) -> Result<(), Error> {
        self.state.borrow_mut().invoked.push(id.to_owned());
        Ok(())
    }

    fn choose_engine_host(
        &self,
        id: &str,
    ) -> Result<(), Error> {
        if self.state.borrow().refusing {
            return Err(Error::Unavailable(REFUSAL_REASON.to_owned()));
        }
        id.clone_into(&mut self.state.borrow_mut().snapshot.engine_host);
        self.notify(&Change::EngineHost);
        Ok(())
    }
}

impl Follow for FakeBackend {
    fn subscribe(
        &self,
        listener: Listener,
    ) -> Subscription {
        let id = {
            let mut state = self.state.borrow_mut();
            state.next_listener += 1;
            let id = state.next_listener;
            state.listeners.insert(id, listener);
            id
        };
        let state = Rc::clone(&self.state);
        Subscription::new(move || {
            state.borrow_mut().listeners.remove(&id);
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_refused_write_names_the_key() {
        let backend = FakeBackend::default();
        backend.refuse_writes();
        let key = Key::from("tabSize");
        let refused = backend.set(&key, Value::Bool(true));
        assert!(matches!(refused, Err(Error::Rejected { key: named, .. }) if named == key));
        assert_eq!(backend.snapshot(), Snapshot::default());
    }
}

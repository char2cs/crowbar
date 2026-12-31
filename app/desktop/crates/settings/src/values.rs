mod access;
mod entry;
mod error;
mod look_choice;

pub use access::Backend;
pub use access::Change;
pub use access::Read;
pub use access::Subscription;
pub use access::Write;
pub use access::{Follow, Listener};
pub use entry::Choice;
pub use entry::EngineHost;
pub use entry::Key;
pub use entry::Snapshot;
pub use entry::Value;
pub use error::Error;
pub use look_choice::LookChoice;

use std::collections::BTreeMap;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct Values(BTreeMap<Key, Value>);

impl Values {
    pub fn get(
        &self,
        key: &Key,
    ) -> Option<&Value> {
        self.0.get(key)
    }

    pub fn set(
        &mut self,
        key: Key,
        value: Value,
    ) {
        self.0.insert(key, value);
    }

    #[must_use]
    pub fn with(
        mut self,
        key: impl Into<Key>,
        value: impl Into<Value>,
    ) -> Self {
        self.set(key.into(), value.into());
        self
    }

    pub fn remove(
        &mut self,
        key: &Key,
    ) {
        self.0.remove(key);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn set_get_and_remove_round_trip() {
        let key = Key::from("tabSize");
        let mut values = Values::default().with("tabSize", 4.0);
        assert_eq!(values.get(&key), Some(&Value::Number(4.0)));
        values.set(key.clone(), Value::Number(8.0));
        assert_eq!(values.get(&key), Some(&Value::Number(8.0)));
        values.remove(&key);
        assert_eq!(values.get(&key), None);
    }
}

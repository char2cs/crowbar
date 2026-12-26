use crate::values::entry::Key;
use crate::values::entry::Snapshot;
use crate::values::entry::Value;

pub trait Read {
    fn snapshot(&self) -> Snapshot;

    fn get(
        &self,
        key: &Key,
    ) -> Option<Value>;
}

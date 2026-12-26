use crate::values::entry::Key;
use crate::values::entry::Value;

#[derive(Debug, Clone, PartialEq)]
#[non_exhaustive]
pub enum Change {
    Setting(Key, Value),
    Cleared(Key),
    Records(String),
    EngineHost,
    Extensions,
}

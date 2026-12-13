use crate::values::key::Key;
use crate::values::value::Value;

#[derive(Debug, Clone, PartialEq)]
#[non_exhaustive]
pub enum Change {
    Setting(Key, Value),
    Cleared(Key),
    Records(String),
    EngineHost,
    Extensions,
}

use crate::state::records::RecordCommand;
use crate::values::Key;
use crate::values::Value;

#[derive(Debug, Clone, PartialEq)]
pub enum Effect {
    Write(Key, Value),
    Invoke(String),
    ChooseEngineHost(String),
    Record {
        source: String,
        record: String,
        command: RecordCommand,
    },
}

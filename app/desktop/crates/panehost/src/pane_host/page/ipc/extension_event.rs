use protocol::{EventName, ExtensionId, SpaceId};
use serde_json::Value;

#[derive(Debug, Clone, PartialEq)]
pub struct ExtensionEvent {
    pub extension_id: ExtensionId,
    pub space_id: Option<SpaceId>,
    pub name: EventName,
    pub payload: Value,
}

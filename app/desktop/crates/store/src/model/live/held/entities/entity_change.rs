use daemonapi::Frame;
use serde_json::Value;

use crate::model::live::held::entities::entity_error::EntityError;
use crate::model::live::held::entities::entity_kind::EntityKind;

#[derive(Debug, Clone)]
pub(crate) struct EntityChange {
    pub(crate) scope: String,
    pub(crate) kind: EntityKind,
    pub(crate) id: String,
    pub(crate) version: u64,
    pub(crate) data: Option<Value>,
    pub(crate) gone: bool,
}

impl EntityChange {
    pub(crate) fn of(frame: Frame) -> Option<Result<Self, EntityError>> {
        let Frame::Entity {
            scope,
            kind,
            id,
            v,
            data,
            gone,
        } = frame
        else {
            return None;
        };
        let Some(parsed) = EntityKind::parse(&kind) else {
            return Some(Err(EntityError::UnknownKind { scope, kind }));
        };
        Some(Ok(Self {
            scope,
            kind: parsed,
            id,
            version: v,
            data,
            gone,
        }))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn read(text: &str) -> Option<Result<EntityKind, String>> {
        let change = EntityChange::of(Frame::decode(text).unwrap())?;
        Some(
            change
                .map(|change| change.kind)
                .map_err(|error| error.kind().to_owned()),
        )
    }

    #[test]
    fn an_entity_frame_is_read_once_and_any_other_frame_is_none() {
        let cases = [
            (
                r#"{"t":"entity","scope":"spaces","kind":"space","id":"s","v":1}"#,
                Some(Ok(EntityKind::Space)),
            ),
            (
                r#"{"t":"entity","scope":"spaces","kind":"chat","id":"c","v":1}"#,
                Some(Err("chat".to_owned())),
            ),
            (r#"{"t":"synced","scope":"spaces"}"#, None),
        ];
        for (text, expected) in cases {
            assert_eq!(read(text), expected, "{text}");
        }
    }
}

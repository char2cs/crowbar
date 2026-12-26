use serde::Deserialize;
use serde_json::Value;

use crate::slots::marking::decoration::Decoration;
use crate::slots::marking::decoration_kind::DecorationKind;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct ItemView {
    pub kind: String,
    #[serde(default)]
    pub data: Value,
}

impl ItemView {
    pub(crate) fn decoration(
        self,
        owner: &str,
    ) -> Option<Decoration> {
        let kind = DecorationKind::parse(&self.kind)?;
        Some(Decoration {
            owner: owner.to_owned(),
            kind,
            data: self.data,
        })
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn a_known_item_becomes_a_decoration_and_an_unknown_one_is_skipped() {
        let known: ItemView =
            serde_json::from_value(json!({"kind": "badge", "data": {"text": "M"}})).unwrap();
        let unknown: ItemView = serde_json::from_value(json!({"kind": "sparkle"})).unwrap();
        let decoration = known.decoration("git").unwrap();
        assert_eq!(decoration.owner, "git");
        assert_eq!(decoration.kind, DecorationKind::Badge);
        assert_eq!(decoration.data, json!({"text": "M"}));
        assert!(unknown.decoration("git").is_none());
    }
}

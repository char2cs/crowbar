use serde::{Deserialize, Deserializer};
use sidebar::{Anchoring, Attention, Expansion, RowFlow};

use crate::model::live::ChildOrder;
use crate::model::wire;

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[serde(default)]
pub(crate) struct RowOptions {
    #[serde(rename = "newestFirst", deserialize_with = "order")]
    pub(crate) children: ChildOrder,
    #[serde(rename = "folded", deserialize_with = "start")]
    pub(crate) starts: Expansion,
    #[serde(rename = "fixed", deserialize_with = "anchoring")]
    pub(crate) anchoring: Anchoring,
    #[serde(deserialize_with = "wire::field")]
    pub(crate) attention: Attention,
    #[serde(deserialize_with = "wire::field")]
    pub(crate) flow: Option<RowFlow>,
}

fn order<'de, D: Deserializer<'de>>(deserializer: D) -> Result<ChildOrder, D::Error> {
    let newest_first: bool = wire::field(deserializer)?;
    let chats_first = newest_first.then_some(ChildOrder::ChatsFirst);
    Ok(chats_first.unwrap_or_default())
}

fn start<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Expansion, D::Error> {
    let folded: bool = wire::field(deserializer)?;
    let collapsed = folded.then_some(Expansion::Collapsed);
    Ok(collapsed.unwrap_or_default())
}

fn anchoring<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Anchoring, D::Error> {
    let fixed: bool = wire::field(deserializer)?;
    let anchored = fixed.then_some(Anchoring::Anchored);
    Ok(anchored.unwrap_or_default())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_switch_of_the_wire_names_its_state() {
        let cases = [
            (
                r#"{"newestFirst":true,"folded":true,"fixed":true}"#,
                (
                    ChildOrder::ChatsFirst,
                    Expansion::Collapsed,
                    Anchoring::Anchored,
                ),
            ),
            (
                r#"{"newestFirst":false,"folded":null,"fixed":1}"#,
                (ChildOrder::Listed, Expansion::Expanded, Anchoring::Loose),
            ),
        ];
        for (json, expected) in cases {
            let options: RowOptions = serde_json::from_str(json).unwrap();
            let found = (options.children, options.starts, options.anchoring);
            assert_eq!(found, expected, "{json}");
        }
    }
}

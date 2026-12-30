pub(crate) mod chat;
pub(super) mod contribution;
pub(super) mod flow;
pub(super) mod footer;
pub(super) mod form;
pub(super) mod notice;
pub(super) mod slot_tone;

use serde::de::DeserializeOwned;
use serde::{Deserialize, Deserializer, Serialize};
use serde_json::Value;

use crate::control::payload::Contribution;

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(bound(deserialize = "T: DeserializeOwned"), transparent)]
pub struct SlotItems<T>(#[serde(deserialize_with = "skip_unknown")] pub Vec<Contribution<T>>);

fn skip_unknown<'de, D, T>(deserializer: D) -> Result<Vec<Contribution<T>>, D::Error>
where
    D: Deserializer<'de>,
    T: DeserializeOwned,
{
    let entries = Vec::<Value>::deserialize(deserializer)?;
    Ok(entries
        .into_iter()
        .filter_map(|entry| serde_json::from_value(entry).ok())
        .collect())
}

#[cfg(test)]
mod tests {
    use serde::Serialize;
    use serde::de::DeserializeOwned;

    use super::*;
    use crate::control::payload::{
        AttachmentType, BlockRenderer, Chip, ComposerAction, Footer, Notice,
    };

    #[test]
    fn every_kind_of_item_round_trips() {
        let cases: [(&str, Rewrite, &str); 6] = [
            (
                "composer actions",
                rewritten::<ComposerAction>,
                r#"[{"extensionId":"draw","id":"draw.new","label":"New drawing","icon":"pencil","enabled":true,"checked":false,"params":{"kind":"sketch"}}]"#,
            ),
            (
                "attachment types",
                rewritten::<AttachmentType>,
                r#"[{"extensionId":"draw","id":"drawing","title":"Drawing","icon":"pencil","mime":["image/svg+xml"],"open":"draw.open"}]"#,
            ),
            (
                "block renderers",
                rewritten::<BlockRenderer>,
                r#"[{"extensionId":"draw","lang":"drawing","entry":"ui/block.html"}]"#,
            ),
            (
                "chips",
                rewritten::<Chip>,
                r#"[{"extensionId":"git","icon":"git-pull-request","segments":[{"text":"+4","tone":"positive","mono":true},{"text":"-1","tone":"negative","mono":false}],"action":"git.openReview"}]"#,
            ),
            (
                "notices",
                rewritten::<Notice>,
                r#"[{"extensionId":"git","text":"Moved to feat-x","tone":"muted","action":"git.retry","turnId":"u1","params":{"branch":"feat/x"}}]"#,
            ),
            (
                "footers",
                rewritten::<Footer>,
                r#"[{"extensionId":"git","fields":[{"id":"where","label":"Where","kind":{"kind":"select","value":{"kind":"fixed","value":[{"value":"here","label":"This worktree","enabled":true}]}},"required":true,"default":"here","showIf":["mode","new"]},{"id":"push","label":"Push","kind":{"kind":"toggle","value":false},"required":false},{"id":"name","label":"Name","kind":{"kind":"text"},"required":false}],"submit":"git.create"}]"#,
            ),
        ];
        for (name, rewrite, text) in cases {
            assert_eq!(rewrite(text), text, "{name}");
        }
    }

    #[test]
    fn the_wire_contracts_notice_is_accepted() {
        let wire: Value =
            serde_json::from_str(include_str!("../../../../../testdata/wire.json")).unwrap();
        let entries = wire["rest"]["decorations"]["data"]["entries"]
            .as_array()
            .unwrap();
        let notice = entries
            .iter()
            .flat_map(|entry| entry["items"].as_array().unwrap())
            .find(|item| item["kind"] == "notice")
            .unwrap();
        let notice: Notice = serde_json::from_value(notice["data"].clone()).unwrap();
        assert_eq!(notice.params["path"], "notes.txt");
    }

    type Rewrite = fn(&str) -> String;

    fn rewritten<T>(text: &str) -> String
    where
        T: Serialize + DeserializeOwned,
    {
        let items: SlotItems<T> = serde_json::from_str(text).unwrap();
        serde_json::to_string(&items).unwrap()
    }

    #[test]
    fn an_item_this_reader_does_not_know_is_skipped() {
        let text = r#"[{"extensionId":"git","segments":[{"text":"+1","tone":"positive"}]},{"extensionId":"git","segments":[{"text":"x","tone":"sparkly"}]},{"unrelated":1},"text"]"#;
        let items: SlotItems<Chip> = serde_json::from_str(text).unwrap();
        assert_eq!(items.0.len(), 1);
    }
}

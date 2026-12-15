pub(super) mod attachment_type;
pub(super) mod block_renderer;
pub(super) mod chip;
pub(super) mod choice;
pub(super) mod composer_action;
pub(super) mod contribution;
pub(super) mod field;
pub(super) mod field_kind;
pub(super) mod footer;
pub(super) mod notice;
pub(super) mod options_source;
pub(super) mod segment;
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
    fn chips_notices_and_footers_round_trip() {
        let chips = r#"[{"extensionId":"git","icon":"git-pull-request","segments":[{"text":"+4","tone":"positive","mono":true},{"text":"-1","tone":"negative","mono":false}],"action":"git.openReview"}]"#;
        let notices = r#"[{"extensionId":"git","text":"Moved to feat-x","tone":"muted","action":"git.retry","turnId":"u1","params":{"branch":"feat/x"}}]"#;
        let footers = r#"[{"extensionId":"git","fields":[{"id":"where","label":"Where","kind":{"kind":"select","value":{"kind":"fixed","value":[{"value":"here","label":"This worktree","enabled":true}]}},"required":true,"default":"here","showIf":["mode","new"]},{"id":"push","label":"Push","kind":{"kind":"toggle","value":false},"required":false},{"id":"name","label":"Name","kind":{"kind":"text"},"required":false}],"submit":"git.create"}]"#;
        let actions = r#"[{"extensionId":"draw","id":"draw.new","label":"New drawing","icon":"pencil","enabled":true,"checked":false,"params":{"kind":"sketch"}}]"#;
        let attachment_types = r#"[{"extensionId":"draw","id":"drawing","title":"Drawing","icon":"pencil","mime":["image/svg+xml"],"open":"draw.open"}]"#;
        let block_renderers =
            r#"[{"extensionId":"draw","lang":"drawing","entry":"ui/block.html"}]"#;
        assert_round_trips::<ComposerAction>(actions);
        assert_round_trips::<AttachmentType>(attachment_types);
        assert_round_trips::<BlockRenderer>(block_renderers);
        assert_round_trips::<Chip>(chips);
        assert_round_trips::<Notice>(notices);
        assert_round_trips::<Footer>(footers);
    }

    fn assert_round_trips<T>(text: &str)
    where
        T: Serialize + DeserializeOwned,
    {
        let items: SlotItems<T> = serde_json::from_str(text).unwrap();
        assert_eq!(serde_json::to_string(&items).unwrap(), text);
    }

    #[test]
    fn an_item_this_reader_does_not_know_is_skipped() {
        let text = r#"[{"extensionId":"git","segments":[{"text":"+1","tone":"positive"}]},{"extensionId":"git","segments":[{"text":"x","tone":"sparkly"}]},{"unrelated":1},"text"]"#;
        let items: SlotItems<Chip> = serde_json::from_str(text).unwrap();
        assert_eq!(items.0.len(), 1);
    }
}

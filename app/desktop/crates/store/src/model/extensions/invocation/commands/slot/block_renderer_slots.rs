use protocol::{BlockRenderer, Contribution, DisplayText, ExtensionId, SlotItems};

use crate::extensions::declaration::declared::content::block_renderer_decl::BlockRendererDecl;
use crate::extensions::declaration::views::entry_view::EntryView;

pub(crate) fn declared(entries: &[EntryView]) -> SlotItems<BlockRenderer> {
    SlotItems(entries.iter().filter_map(of_entry).flatten().collect())
}

fn of_entry(entry: &EntryView) -> Option<Vec<Contribution<BlockRenderer>>> {
    let extension_id = ExtensionId::new(&entry.id).ok()?;
    let items = entry.block_renderers.iter().filter_map(item_of);
    let owned = items.map(|item| Contribution {
        extension_id: extension_id.clone(),
        item,
    });
    Some(owned.collect())
}

fn item_of(decl: &BlockRendererDecl) -> Option<BlockRenderer> {
    if decl.lang.is_empty() || decl.entry.is_empty() {
        return None;
    }
    Some(BlockRenderer {
        lang: DisplayText::new(&decl.lang).ok()?,
        entry: DisplayText::new(&decl.entry).ok()?,
    })
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn each_declared_renderer_is_offered_by_its_extension_and_one_without_an_entry_is_skipped() {
        let entries: Vec<EntryView> = serde_json::from_value(json!([
            {"id": "draw", "blockRenderers": [
                {"lang": "drawing", "entry": "ui/block.html"},
                {"lang": "empty"}
            ]}
        ]))
        .unwrap_or_default();
        let expected =
            json!([{"extensionId": "draw", "lang": "drawing", "entry": "ui/block.html"}]);
        assert_eq!(serde_json::to_value(declared(&entries)).unwrap(), expected);
    }
}

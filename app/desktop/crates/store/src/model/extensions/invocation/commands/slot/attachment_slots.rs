use protocol::{AttachmentType, CommandId, Contribution, DisplayText, ExtensionId, SlotItems};

use crate::extensions::declaration::declared::content::attachment_type_decl::AttachmentTypeDecl;
use crate::extensions::declaration::views::entry_view::EntryView;

pub(crate) fn declared(entries: &[EntryView]) -> SlotItems<AttachmentType> {
    SlotItems(entries.iter().filter_map(of_entry).flatten().collect())
}

fn of_entry(entry: &EntryView) -> Option<Vec<Contribution<AttachmentType>>> {
    let extension_id = ExtensionId::new(&entry.id).ok()?;
    let items = entry.attachment_types.iter().filter_map(item_of);
    let owned = items.map(|item| Contribution {
        extension_id: extension_id.clone(),
        item,
    });
    Some(owned.collect())
}

fn item_of(decl: &AttachmentTypeDecl) -> Option<AttachmentType> {
    let mime: Result<Vec<DisplayText>, _> = decl.mime.iter().map(DisplayText::new).collect();
    Some(AttachmentType {
        id: DisplayText::new(&decl.id).ok()?,
        title: DisplayText::new(&decl.title).ok()?,
        icon: Some(&decl.icon)
            .filter(|icon| !icon.is_empty())
            .and_then(|icon| DisplayText::new(icon).ok()),
        mime: mime.ok()?,
        open: CommandId::new(&decl.open).ok()?,
    })
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn each_declared_type_is_offered_by_its_extension_and_one_without_an_open_action_is_skipped() {
        let entries: Vec<EntryView> = serde_json::from_value(json!([
            {"id": "draw", "attachmentTypes": [
                {"id": "drawing", "title": "Drawing", "icon": "pencil", "mime": ["image/svg+xml"], "open": "draw.open"},
                {"id": "plain", "title": "Plain", "mime": [], "open": "draw.plain"},
                {"id": "broken", "title": "Broken"}
            ]},
            {"id": "other"}
        ]))
        .unwrap_or_default();
        let expected = json!([
            {"extensionId": "draw", "id": "drawing", "title": "Drawing", "icon": "pencil",
             "mime": ["image/svg+xml"], "open": "draw.open"},
            {"extensionId": "draw", "id": "plain", "title": "Plain", "mime": [], "open": "draw.plain"}
        ]);
        assert_eq!(serde_json::to_value(declared(&entries)).unwrap(), expected);
    }
}

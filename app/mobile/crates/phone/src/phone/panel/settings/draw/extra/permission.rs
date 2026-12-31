use settings::ExtensionSection;
use sheet::Page;

use crate::phone::panel::settings::draw::drawing::Drawing;
use crate::phone::panel::settings::draw::piece;
use crate::phone::panel::settings::draw::record::listed;
use crate::phone::panel::settings::opened::place::Place;

pub(in crate::phone::panel::settings::draw) fn page(
    drawing: &mut Drawing<'_>,
    (place, extension): (&Place, &str),
) -> Option<Page> {
    let asked = drawing.source.records.permissions(extension)?;
    let source = ExtensionSection::Permissions.source(extension);
    let row = |record| listed(drawing, (&source, &[]), record);
    let rows = asked.permissions.iter().map(row).collect();
    Some(Page {
        id: place.id(),
        title: format!("{} permissions", asked.name),
        detail: asked.note,
        sections: vec![piece::section(&source, rows)],
        buttons: Vec::new(),
    })
}

#[cfg(test)]
mod tests {
    use settings::{PageId, PermissionSheet, Record, RecordAction, RecordCommand, Records};

    use super::*;
    use crate::phone::panel::settings::test_support::{Room, backend};

    #[test]
    fn permissions_are_a_page_that_goes_with_its_extension() {
        let grant = Record::new("net", "Connect").action(RecordAction::text("approve", "Approve"));
        let asked = PermissionSheet {
            name: "Notes".into(),
            note: None,
            permissions: vec![grant],
        };
        let manage = Record::new("notes", "1 needs your approval")
            .action(RecordAction::text("permissions", "Review\u{2026}"));
        let notes = Record::new("notes", "Notes").opening(PageId::of_extension("notes"));
        let source = ExtensionSection::Approval.source("notes");
        let backend = backend()
            .with_records("extensions", Records::Ready(vec![notes]))
            .with_records(&source, Records::Ready(vec![manage]))
            .with_permissions("notes", asked);
        let mut room = Room::open(backend);
        room.press("root:extensions/open");
        room.press("extensions:notes/open");
        room.press(&format!("{source}:notes/permissions"));
        assert_eq!(room.page().title, "Notes permissions");
        let source = ExtensionSection::Permissions.source("notes");
        room.press(&format!("{source}:net/approve"));
        let action = "approve".to_owned();
        let want = (source, "net".to_owned(), RecordCommand::Run { action });
        assert_eq!(room.backend.commands(), [want]);
        room.backend.uninstall("notes");
        room.panel.follow();
        assert_ne!(room.page().title, "Notes permissions");
    }
}

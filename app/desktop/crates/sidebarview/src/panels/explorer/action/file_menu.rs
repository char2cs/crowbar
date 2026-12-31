use gpui::{ClipboardItem, SharedString};
use sidebar::{FileAction, FileEntry, MenuScope, file_items};
use ui::{MenuAction, MenuItem};

use crate::panels::explorer::tree::FileTreeEntry;
use crate::sidebar::{RowAction, RowHandler};

pub(crate) fn file_menu(
    entry: &FileTreeEntry,
    scope: &MenuScope,
    handler: &RowHandler,
) -> Vec<MenuItem> {
    file_items((&entry.path, entry.kind), scope)
        .into_iter()
        .map(|item| match item {
            Some(file_entry) => menu_row(file_entry, (&entry.path, handler)),
            None => MenuItem::Separator,
        })
        .collect()
}

fn menu_row(
    (label, action): FileEntry,
    (path, handler): (&str, &RowHandler),
) -> MenuItem {
    let (path, handler) = (path.to_owned(), std::rc::Rc::clone(handler));
    let row = MenuAction::new(SharedString::from(label), move |window, cx| match &action {
        FileAction::Do(intent) => handler(RowAction::Intent(intent.clone()), window, cx),
        FileAction::CopyText(text, note) => {
            cx.write_to_clipboard(ClipboardItem::new_string(text.clone()));
            handler(RowAction::Copied(path.clone(), *note), window, cx);
        },
    });
    MenuItem::Action(row)
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use sidebar::FileKind;

    use super::*;

    #[test]
    fn every_entry_is_a_row_and_every_rule_a_separator() {
        let entry = FileTreeEntry {
            path: "src/a.rs".into(),
            name: "a.rs".into(),
            depth: 1,
            kind: FileKind::File,
            badges: Vec::new(),
            counts: None,
        };
        let handler: RowHandler = Rc::new(|_, _, _| {});
        let items = file_menu(&entry, &MenuScope::default(), &handler);
        let rules: Vec<_> = items
            .iter()
            .map(|item| matches!(item, MenuItem::Separator))
            .collect();
        let known = file_items(("src/a.rs", FileKind::File), &MenuScope::default());
        let expected: Vec<_> = known.iter().map(Option::is_none).collect();
        assert_eq!(rules, expected);
        assert!(rules.contains(&true) && rules.contains(&false));
    }
}

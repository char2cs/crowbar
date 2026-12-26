use crate::extensions::declaration::modal::modal_opening::ModalOpening;
use keymap::Opens;

use crate::extensions::declaration::views::entry_view::{EntryView, ROW_SURFACE};
use crate::model::live::DraftThread;

#[derive(Debug, Clone, PartialEq)]
pub enum RowOpening {
    Call,
    Modal(Box<ModalOpening>),
    NewThread(DraftThread),
    IdeTab(String),
    Sidebar(String),
    Held,
}

impl From<Opens> for RowOpening {
    fn from(opens: Opens) -> Self {
        match opens {
            Opens::IdeTab(tab) => Self::IdeTab(tab),
            Opens::Sidebar(panel) => Self::Sidebar(panel),
        }
    }
}

impl RowOpening {
    pub(crate) fn holds(
        entries: &[EntryView],
        (extension, action): (&str, &str),
    ) -> bool {
        entries
            .iter()
            .filter(|entry| entry.id == extension)
            .flat_map(|entry| &entry.actions)
            .any(|decl| decl.id == action && decl.surface == ROW_SURFACE && decl.hold)
    }

    pub(crate) fn new_thread_mode<'a>(
        entries: &'a [EntryView],
        (extension, action): (&str, &str),
    ) -> Option<&'a str> {
        entries
            .iter()
            .filter(|entry| entry.id == extension)
            .flat_map(|entry| &entry.actions)
            .filter(|decl| decl.id == action && decl.surface == ROW_SURFACE)
            .filter_map(|decl| decl.opens.as_ref()?.new_thread.as_ref())
            .map(|opens| opens.mode.as_str())
            .next()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const ENTRIES: &str = concat!(
        r#"[{"id":"git","actions":["#,
        r#"{"id":"git.import","surface":"row","opens":{"newThread":{"mode":"import"}}},"#,
        r#"{"id":"git.space-import","surface":"space","opens":{"newThread":{"mode":"import"}}},"#,
        r#"{"id":"git.plain","surface":"row"}]}]"#,
    );

    #[test]
    fn only_a_row_item_that_declares_hold_is_held() {
        let held = concat!(
            r#"[{"id":"git","actions":[{"id":"git.prune","surface":"row","hold":true},"#,
            r#"{"id":"git.space-prune","surface":"space","hold":true},"#,
            r#"{"id":"git.plain","surface":"row"}]}]"#,
        );
        let entries: Vec<EntryView> = serde_json::from_str(held).unwrap();
        let cases = [
            ("git", "git.prune", true),
            ("git", "git.space-prune", false),
            ("git", "git.plain", false),
            ("other", "git.prune", false),
        ];
        for (extension, action, holds) in cases {
            let found = RowOpening::holds(&entries, (extension, action));
            assert_eq!(found, holds, "{action}");
        }
    }

    #[test]
    fn only_a_row_item_declaring_a_new_thread_names_its_mode() {
        let entries: Vec<EntryView> = serde_json::from_str(ENTRIES).unwrap();
        let cases = [
            ("git", "git.import", Some("import")),
            ("git", "git.space-import", None),
            ("git", "git.plain", None),
            ("git", "git.absent", None),
            ("other", "git.import", None),
        ];
        for (extension, action, mode) in cases {
            let found = RowOpening::new_thread_mode(&entries, (extension, action));
            assert_eq!(found, mode, "{action}");
        }
    }
}

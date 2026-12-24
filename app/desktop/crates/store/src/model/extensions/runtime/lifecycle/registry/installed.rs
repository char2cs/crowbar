use crate::extensions::declaration::views::entry_view::EntryView;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Installed {
    Declared(EntryView),
    Unread(EntryView),
}

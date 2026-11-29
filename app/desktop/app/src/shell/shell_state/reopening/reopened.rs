use layout::TabId;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Reopened {
    Nothing,
    File,
    View(TabId),
}

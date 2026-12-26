#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub enum TabAccess {
    #[default]
    Writable,
    ReadOnly(gpui::SharedString),
}

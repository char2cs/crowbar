use gpui::SharedString;
use ui::IconName;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HeaderButton {
    pub id: &'static str,
    pub icon: IconName,
    pub label: SharedString,
}

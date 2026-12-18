use gpui::SharedString;
use protocol::PaneId;

use crate::tab::member::member_focus::MemberFocus;
use crate::tab::member::member_kind::MemberKind;

#[derive(Debug, Clone, PartialEq)]
pub struct MemberView {
    pub pane: PaneId,
    pub label: SharedString,
    pub provisional: bool,
    pub working: bool,
    pub kind: MemberKind,
    pub mark: Option<sidebar::Mark>,
    pub focus: MemberFocus,
}

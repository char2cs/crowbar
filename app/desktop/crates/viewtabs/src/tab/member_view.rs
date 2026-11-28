use gpui::SharedString;
use protocol::PaneId;

use crate::tab::member_focus::MemberFocus;
use crate::tab::member_glyph::MemberGlyph;
use crate::tab::member_kind::MemberKind;

#[derive(Debug, Clone, PartialEq)]
pub struct MemberView {
    pub pane: PaneId,
    pub label: SharedString,
    pub provisional: bool,
    pub working: bool,
    pub kind: MemberKind,
    pub glyph: Option<MemberGlyph>,
    pub focus: MemberFocus,
}

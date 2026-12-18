use layout::TabId;

use crate::tab::member::member_view::MemberView;

#[derive(Debug, Clone, PartialEq)]
pub struct TabView {
    pub id: TabId,
    pub members: Vec<MemberView>,
    pub pinned: bool,
}

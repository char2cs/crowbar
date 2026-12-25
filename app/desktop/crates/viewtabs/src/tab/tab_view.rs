use layout::TabId;

use crate::tab::member::member_view::MemberView;
use crate::tab_bar::TabBar;

#[derive(Debug, Clone, PartialEq)]
pub struct TabView {
    pub id: TabId,
    pub members: Vec<MemberView>,
    pub pinned: bool,
}

impl TabBar {
    #[must_use]
    pub fn labels(&self) -> Vec<String> {
        let members = self.tabs.iter().flat_map(|tab| &tab.members);
        members.map(|member| member.label.to_string()).collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_bar_with_no_tabs_has_no_labels() {
        assert_eq!(TabBar::new(|| TabId(1)).labels(), Vec::<String>::new());
    }
}

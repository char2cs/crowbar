use protocol::PaneId;

use crate::ide::pane_group::PaneGroup;

impl PaneGroup {
    #[must_use]
    pub fn top(&self) -> Option<&PaneId> {
        self.chat.as_ref().or_else(|| self.tabs.first())
    }

    #[must_use]
    pub fn contains(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.chat.as_ref() == Some(pane) || self.tabs.contains(pane)
    }

    pub(crate) fn members(&self) -> Vec<PaneId> {
        self.chat.iter().chain(&self.tabs).cloned().collect()
    }

    pub(crate) fn len(&self) -> usize {
        self.tabs.len()
    }

    pub(crate) fn is_empty(&self) -> bool {
        self.chat.is_none() && self.tabs.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn id(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    #[test]
    fn the_top_of_a_group_is_its_chat_else_its_first_tab() {
        let mut group = PaneGroup::single(id("t1"));
        group.insert(id("t2"), None).unwrap();
        assert_eq!(group.top(), Some(&id("t1")), "no chat");
        group.chat = Some(id("c"));
        assert_eq!(group.top(), Some(&id("c")), "the chat");
    }
}

use protocol::PaneId;

use crate::ide::pane_group::PaneGroup;

impl PaneGroup {
    #[must_use]
    pub fn fixed(&self) -> Option<&PaneId> {
        self.fixed.as_ref()
    }

    pub(crate) fn fix(
        &mut self,
        pane: &PaneId,
    ) {
        let Some(at) = self.tabs.iter().position(|member| member == pane) else {
            return;
        };
        let moved = self.tabs.remove(at);
        self.tabs.insert(0, moved);
        self.pinned += usize::from(at >= self.pinned);
        self.preview.take_if(|preview| preview == pane);
        self.fixed = Some(pane.clone());
    }

    pub(crate) fn unfix(
        &mut self,
        pane: &PaneId,
    ) {
        if self.fixed.take_if(|fixed| fixed == pane).is_some() {
            self.unpin(pane);
        }
    }

    pub(crate) fn fixed_stands(&self) -> bool {
        self.fixed.as_ref().is_none_or(|fixed| {
            self.chat.is_some() && self.pinned > 0 && self.tabs.first() == Some(fixed)
        })
    }

    pub(crate) fn take_over_from(
        &mut self,
        current: &[&Self],
        copies: &[PaneId],
    ) {
        for copy in copies {
            self.take(copy);
        }
        for now in current {
            self.take_over_one(now);
        }
    }

    fn take_over_one(
        &mut self,
        now: &Self,
    ) {
        if now.chat != self.chat {
            self.drop_stray(now.fixed());
            return;
        }
        self.page_share = now.page_share;
        self.narrow = now.narrow;
        if let Some(old) = self.fixed.clone().filter(|old| now.fixed() != Some(old)) {
            self.unfix(&old);
        }
        let Some(fixed) = now.fixed() else {
            return;
        };
        if !self.tabs.contains(fixed) {
            self.tabs.push(fixed.clone());
        }
        self.fix(fixed);
    }

    fn drop_stray(
        &mut self,
        fixed: Option<&PaneId>,
    ) {
        if let Some(stray) = fixed {
            self.take(stray);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ide::pane_group::narrow::Narrow;

    fn id(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    fn chatting(
        names: &[&str],
        pinned: usize,
    ) -> PaneGroup {
        PaneGroup {
            chat: Some(id("chat")),
            tabs: names.iter().map(|name| id(name)).collect(),
            pinned,
            ..PaneGroup::single(id(names[0]))
        }
    }

    fn fixing(
        names: &[&str],
        fixed: &str,
    ) -> PaneGroup {
        let mut group = chatting(names, 0);
        group.fix(&id(fixed));
        group
    }

    fn holding(fixed: Option<&str>) -> PaneGroup {
        let mut group = chatting(&["a", "b"], 0);
        if let Some(fixed) = fixed {
            group.insert_behind(id(fixed));
            group.fix(&id(fixed));
        }
        group
    }

    fn names(group: &PaneGroup) -> Vec<String> {
        group.tabs().iter().map(ToString::to_string).collect()
    }

    #[test]
    fn a_group_stands_with_its_fixed_tab_first_pinned_and_beside_a_chat() {
        let fine = fixing(&["a", "b"], "b");
        let cases = [
            ("fine", fine.clone(), true),
            (
                "not pinned",
                PaneGroup {
                    pinned: 0,
                    ..fine.clone()
                },
                false,
            ),
            (
                "not first",
                PaneGroup {
                    fixed: Some(id("a")),
                    ..fine.clone()
                },
                false,
            ),
            ("no chat", PaneGroup { chat: None, ..fine }, false),
        ];
        for (name, group, stands) in cases {
            assert_eq!(group.fixed_stands(), stands, "{name}");
        }
    }

    #[test]
    fn a_tab_fixed_elsewhere_now_does_not_stay_in_this_group() {
        let mut here = chatting(&["a", "w"], 0);
        let mut there = fixing(&["w"], "w");
        there.chat = Some(id("other"));
        here.take_over_from(&[&there], &[]);
        assert_eq!(names(&here), ["a"]);
    }

    #[test]
    fn taking_over_keeps_what_the_page_of_the_current_group_asks() {
        let mut earlier = chatting(&["a"], 0);
        let current = PaneGroup {
            page_share: Some(0.6),
            narrow: Some(Narrow::Below),
            ..chatting(&["a"], 0)
        };
        earlier.take_over_from(&[&current], &[]);
        assert_eq!(earlier.page_share, current.page_share);
        assert_eq!(earlier.narrow, current.narrow);
    }

    #[test]
    fn a_copy_of_a_fixed_page_is_taken_out_of_the_group() {
        let mut earlier = chatting(&["a", "copy"], 0);
        earlier.take_over_from(&[], &[id("copy")]);
        assert_eq!(names(&earlier), ["a"]);
    }

    #[test]
    fn taking_over_keeps_the_fixed_tab_of_the_current_group() {
        let cases = [
            (
                "gained",
                chatting(&["a", "b"], 0),
                Some("b"),
                vec!["b", "a"],
            ),
            (
                "brought back",
                chatting(&["a"], 0),
                Some("w"),
                vec!["w", "a"],
            ),
            ("released", fixing(&["b", "a"], "b"), None, vec!["b", "a"]),
        ];
        for (name, mut earlier, fixed, expected) in cases {
            let current = holding(fixed);
            earlier.take_over_from(&[&current], &[]);
            assert_eq!(names(&earlier), expected, "{name}");
            assert_eq!(earlier.fixed(), current.fixed(), "{name}");
            assert!(earlier.fixed_stands(), "{name}");
        }
    }
}

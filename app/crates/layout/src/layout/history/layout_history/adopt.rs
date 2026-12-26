use crate::identity::space_id::SpaceId;
use crate::identity::tab_id::TabId;
use crate::layout::history::layout_history::LayoutHistory;

impl LayoutHistory {
    pub(crate) fn carry_adoption(
        &mut self,
        tab: TabId,
        (from, to): (&SpaceId, &SpaceId),
    ) {
        for step in self.undo.iter_mut().chain(&mut self.redo) {
            step.arrangement.adopt(tab, (from, to));
            let left_changed = step.spaces.contains(from);
            step.spaces.extend(left_changed.then(|| to.clone()));
        }
    }
}

#[cfg(test)]
mod tests {
    use crate::identity::space_id::SpaceId;
    use crate::identity::tab_id::TabId;
    use crate::layout::command::Command;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::tab::Tab;
    use crate::test_support::layout_fixtures::{chat, open};

    fn add(
        id: u64,
        space: &str,
    ) -> Command {
        Command::AddTab {
            id: TabId(id),
            title: String::new(),
            space: SpaceId::new(space),
        }
    }

    fn adopt(space: &str) -> Command {
        Command::AdoptSpace {
            tab: TabId(1),
            space: SpaceId::new(space),
        }
    }

    fn space_of_first(history: &LayoutHistory) -> Option<&str> {
        history.layout().tab(TabId(1)).map(Tab::space)
    }

    #[test]
    fn an_adopted_tab_keeps_its_space_through_undo_and_redo() {
        let mut history = LayoutHistory::default();
        for step in [
            add(1, ""),
            open(1, chat("a", "c-a")),
            add(2, "p1"),
            open(2, chat("b", "c-b")),
        ] {
            history.apply(step).unwrap();
        }
        history
            .apply(Command::ActivateTab { tab: TabId(1) })
            .unwrap();
        history.apply(adopt("p2")).unwrap();
        let layout = history.layout();
        assert_eq!(space_of_first(&history), Some("p2"), "adopted");
        assert_eq!(
            layout.showing("p2").map(Tab::id),
            Some(TabId(1)),
            "p2 shows it"
        );
        assert!(
            layout.showing("").is_none(),
            "the empty space shows nothing"
        );
        assert!(history.undo() && history.undo(), "undo the second tab");
        assert_eq!(space_of_first(&history), Some("p2"), "undo keeps the space");
        assert!(history.redo(), "redo");
        assert_eq!(space_of_first(&history), Some("p2"), "redo keeps the space");
        history.layout().validate().unwrap();
    }

    #[test]
    fn a_tab_handed_to_another_space_is_never_undone_back_to_the_one_it_left() {
        let mut history = LayoutHistory::default();
        for step in [add(1, "p1"), open(1, chat("a", "c-a")), add(2, "p2")] {
            history.apply(step).unwrap();
        }
        history.apply(open(1, chat("b", "c-b"))).unwrap();
        history.apply(adopt("p2")).unwrap();
        let layout = history.layout();
        assert_eq!(space_of_first(&history), Some("p2"), "handed over");
        assert!(layout.showing("p1").is_none(), "p1 has nothing left");
        assert!(history.undo(), "undo the second pane");
        assert_eq!(space_of_first(&history), Some("p2"), "undo keeps p2");
        assert!(history.redo(), "redo");
        assert_eq!(space_of_first(&history), Some("p2"), "redo keeps p2");
        history.layout().validate().unwrap();
    }
}

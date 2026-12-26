use std::collections::{BTreeMap, BTreeSet};

use crate::error::Result;
use crate::identity::space_id::SpaceId;
use crate::identity::tab_id::TabId;
use crate::layout::Layout;
use crate::layout::tab::Tab;

impl Layout {
    #[must_use]
    pub fn is_floating(
        &self,
        tab: TabId,
    ) -> bool {
        self.floating.contains(&tab)
    }

    pub fn floating(&self) -> impl Iterator<Item = TabId> + '_ {
        self.floating.iter().copied()
    }

    pub(crate) fn float(
        &mut self,
        id: TabId,
    ) -> Result<()> {
        let index = self.index_of(id)?;
        let space = self.tab_mut(id)?.space.clone();
        self.floating.insert(id);
        self.hand_over(id, &space, index);
        Ok(())
    }

    pub(crate) fn dock(
        &mut self,
        id: TabId,
    ) -> Result<()> {
        let space = self.tab_mut(id)?.space.clone();
        let held = self.showing(space.as_str()).map(Tab::id);
        self.floating.remove(&id);
        if let Some(held) = held {
            self.show(held);
        }
        Ok(())
    }

    pub(crate) fn hand_over(
        &mut self,
        from: TabId,
        space: &SpaceId,
        index: usize,
    ) {
        if self.shown.get(space) != Some(&from) {
            return;
        }
        let docked = |tab: &&Tab| &tab.space == space && !self.floating.contains(&tab.id());
        let after = self.tabs.iter().skip(index).find(docked);
        let heir = after.or_else(|| self.tabs.iter().take(index).rfind(docked));
        match heir.map(Tab::id) {
            Some(heir) => self.shown.insert(space.clone(), heir),
            None => self.shown.remove(space),
        };
    }

    pub(crate) fn restore_shown(
        &mut self,
        shown: BTreeMap<SpaceId, TabId>,
        changed: &BTreeSet<SpaceId>,
    ) {
        let tabs = &self.tabs;
        self.floating
            .retain(|id| tabs.iter().any(|tab| tab.id() == *id));
        let floated = |space: &SpaceId| {
            shown
                .get(space)
                .is_some_and(|id| self.floating.contains(id))
        };
        let stands = |space: &SpaceId, id: TabId| {
            let mut tabs = tabs.iter();
            tabs.any(|tab| tab.id() == id && &tab.space == space)
        };
        self.shown
            .retain(|space, id| !changed.contains(space) || floated(space) && stands(space, *id));
        let docked =
            |(space, id): &(SpaceId, TabId)| changed.contains(space) && !self.floating.contains(id);
        self.shown.extend(shown.into_iter().filter(docked));
    }
}

#[cfg(test)]
mod tests {
    use proptest::prelude::*;

    use crate::error::Error;
    use crate::identity::space_id::SpaceId;
    use crate::identity::tab_id::TabId;
    use crate::layout::Layout;
    use crate::layout::command::Command;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::stored::model::{load, store};
    use crate::layout::tab::Tab;
    use crate::test_support::layout_fixtures::{add, chat, open};
    use crate::test_support::tab_fixtures::{editor, id};

    fn float(tab: u64) -> Command {
        Command::FloatTab { tab: TabId(tab) }
    }

    fn dock(tab: u64) -> Command {
        Command::DockTab { tab: TabId(tab) }
    }

    fn activate(tab: u64) -> Command {
        Command::ActivateTab { tab: TabId(tab) }
    }

    fn close(tab: u64) -> Command {
        Command::CloseTab { tab: TabId(tab) }
    }

    fn carry(
        pane: &str,
        tab: u64,
    ) -> Command {
        Command::MovePaneToTab {
            pane: id(pane),
            to: TabId(tab),
            placement: None,
        }
    }

    fn detach(
        pane: &str,
        tab: u64,
    ) -> Command {
        Command::DetachPane {
            pane: id(pane),
            new_tab: TabId(tab),
            title: String::new(),
        }
    }

    fn adopt(
        tab: u64,
        space: &str,
    ) -> Command {
        Command::AdoptSpace {
            tab: TabId(tab),
            space: SpaceId::new(space),
        }
    }

    fn rename(tab: u64) -> Command {
        Command::RenameTab {
            tab: TabId(tab),
            title: "renamed".into(),
        }
    }

    fn three() -> Vec<Command> {
        let mut commands = Vec::new();
        for (tab, pane) in [(1, "a"), (2, "b"), (3, "c")] {
            commands.push(add(tab));
            commands.push(open(tab, chat(pane, pane)));
        }
        commands
    }

    fn history(after: &[Command]) -> LayoutHistory {
        let mut history = LayoutHistory::default();
        for command in three().iter().chain(after) {
            history.apply(command.clone()).unwrap();
        }
        history
    }

    fn layout(after: &[Command]) -> Layout {
        history(after).layout().clone()
    }

    fn shown(layout: &Layout) -> Option<u64> {
        layout.showing("").map(|tab| tab.id().0)
    }

    fn floating(layout: &Layout) -> Vec<u64> {
        layout.floating().map(|tab| tab.0).collect()
    }

    #[test]
    fn a_floating_tab_is_marked_until_docked_and_is_never_saved() {
        let mut layout = layout(&[float(3), float(1)]);
        assert_eq!(floating(&layout), [1, 3], "marked");
        assert!(layout.is_floating(TabId(1)) && !layout.is_floating(TabId(2)));
        assert_eq!(layout.tabs().len(), 3, "still a tab of the layout");
        layout.validate().unwrap();
        let loaded = load(&store(&layout, &[]).unwrap()).unwrap();
        assert!(floating(loaded.layout()).is_empty(), "not saved");
        let once = layout.clone();
        layout.apply(float(1)).unwrap();
        assert_eq!(layout, once, "floating twice changes nothing");
        layout.apply(dock(1)).unwrap();
        layout.apply(dock(1)).unwrap();
        assert_eq!(floating(&layout), [3], "docked");
        for command in [float(9), dock(9)] {
            let before = layout.clone();
            assert_eq!(layout.apply(command), Err(Error::TabNotFound(TabId(9))));
            assert_eq!(layout, before, "unchanged");
        }
    }

    #[test]
    fn floating_the_shown_tab_hands_the_window_on_as_closing_it_would() {
        let cases = [
            ("the next", vec![activate(2)], 2, Some(3)),
            ("the previous", vec![activate(3)], 3, Some(2)),
            (
                "past a floating one",
                vec![float(2), activate(1)],
                1,
                Some(3),
            ),
            (
                "back past a floating one",
                vec![float(2), activate(3)],
                3,
                Some(1),
            ),
            ("none left", vec![float(1), float(3), activate(2)], 2, None),
            ("not the shown one", vec![activate(2)], 1, Some(2)),
        ];
        for (name, before, tab, heir) in cases {
            let mut floated = layout(&before);
            let mut closed = floated.clone();
            floated.apply(float(tab)).unwrap();
            closed.apply(close(tab)).unwrap();
            assert_eq!(shown(&floated), heir, "{name}: floated");
            assert_eq!(shown(&closed), heir, "{name}: closed");
            floated.validate().unwrap();
            closed.validate().unwrap();
        }
    }

    #[test]
    fn nothing_done_to_a_floating_tab_brings_it_to_the_window() {
        let cases = [
            ("activate", activate(1)),
            ("focus", Command::FocusPane { pane: id("a") }),
            ("open a pane", open(1, chat("n", "n"))),
            ("reveal its pane", open(1, chat("n", "a"))),
            (
                "open into its group",
                Command::OpenPaneInGroup {
                    instance: editor("e"),
                    onto: id("a"),
                    index: None,
                },
            ),
            ("receive a pane", carry("c", 1)),
        ];
        for (name, command) in cases {
            let mut layout = layout(&[float(1), activate(2)]);
            layout.apply(command).unwrap();
            assert_eq!(shown(&layout), Some(2), "{name}");
            layout.validate().unwrap();
        }
    }

    #[test]
    fn docking_never_takes_the_window_from_the_tab_it_shows() {
        let all = [float(1), float(2), float(3)];
        let cases = [
            ("a shown tab stays", vec![activate(2), float(1)], 1, Some(2)),
            ("an empty window takes it", all.to_vec(), 2, Some(2)),
            (
                "an earlier one waits",
                [all.as_slice(), &[dock(2)]].concat(),
                1,
                Some(2),
            ),
        ];
        for (name, before, tab, expected) in cases {
            let mut layout = layout(&before);
            layout.apply(dock(tab)).unwrap();
            assert_eq!(shown(&layout), expected, "{name}");
            layout.validate().unwrap();
        }
    }

    #[test]
    fn a_floating_tab_that_goes_away_leaves_no_mark() {
        let cases = [
            ("closed", close(1)),
            ("last pane closed", Command::ClosePane { pane: id("a") }),
            (
                "all panes closed",
                Command::ClosePanes {
                    panes: vec![id("a")],
                },
            ),
            ("emptied by a move", carry("a", 2)),
        ];
        for (name, command) in cases {
            let mut history = history(&[float(1)]);
            history.apply(command).unwrap();
            assert!(floating(history.layout()).is_empty(), "{name}: unmarked");
            history.layout().validate().unwrap();
            assert!(history.undo(), "{name}: undo");
            assert!(floating(history.layout()).is_empty(), "{name}: docked");
            history.layout().validate().unwrap();
        }
    }

    #[test]
    fn undo_and_redo_keep_the_mark_only_while_the_tab_exists() {
        let mut history = history(&[float(3)]);
        assert!(history.undo(), "undo its pane");
        assert_eq!(floating(history.layout()), [3], "the tab is still there");
        assert!(history.undo(), "undo the tab");
        assert!(floating(history.layout()).is_empty(), "gone with it");
        history.layout().validate().unwrap();
        assert!(history.redo(), "redo");
        assert!(floating(history.layout()).is_empty(), "back docked");
        history.layout().validate().unwrap();
    }

    #[test]
    fn undoing_never_brings_a_floating_tab_to_the_window() {
        let cases = [
            ("keeps what is shown", vec![float(2)], "", Some(3)),
            (
                "in the space that adopted it",
                vec![float(2), adopt(2, "p2")],
                "p2",
                None,
            ),
        ];
        for (name, after, space, expected) in cases {
            let mut history = history(&[vec![activate(2), rename(1)], after].concat());
            assert!(history.undo(), "{name}: undo");
            let layout = history.layout();
            let showing = layout.showing(space).map(|tab| tab.id().0);
            assert_eq!(showing, expected, "{name}");
            assert_eq!(floating(layout), [2], "{name}: still floating");
            layout.validate().unwrap();
            assert!(history.redo(), "{name}: redo");
            history.layout().validate().unwrap();
        }
    }

    #[test]
    fn withdrawing_the_pane_of_a_floating_tab_leaves_no_mark() {
        let compose = Command::Compose {
            space: SpaceId::default(),
            instance: chat("n", "draft-1"),
        };
        let into = Command::OpenComposed {
            pane: id("n"),
            tab: TabId(7),
            floating: true,
        };
        let mut history = history(&[compose, into]);
        history.withdraw(&id("n")).unwrap();
        assert_eq!(floating(history.layout()), [0; 0]);
        assert!(history.layout().tab(TabId(7)).is_none(), "tab gone");
        history.layout().validate().unwrap();
    }

    #[derive(Debug, Clone)]
    enum Move {
        Apply(Box<Command>),
        Undo,
        Redo,
    }

    fn apply(command: Command) -> Move {
        Move::Apply(Box::new(command))
    }

    fn any_move() -> impl Strategy<Value = Move> {
        let tab = 1..5_u64;
        let pane = prop_oneof![Just("a"), Just("b"), Just("c"), Just("d")];
        prop_oneof![
            1 => tab.clone().prop_map(|t| apply(add(t))),
            1 => tab.clone().prop_map(|t| apply(close(t))),
            1 => tab.clone().prop_map(|t| apply(activate(t))),
            3 => tab.clone().prop_map(|t| apply(float(t))),
            2 => tab.clone().prop_map(|t| apply(dock(t))),
            2 => (tab.clone(), pane.clone()).prop_map(|(t, p)| apply(open(t, chat(p, p)))),
            1 => pane.clone().prop_map(|p| apply(Command::ClosePane { pane: id(p) })),
            1 => (pane.clone(), tab.clone()).prop_map(|(p, t)| apply(carry(p, t))),
            1 => (pane, tab.clone()).prop_map(|(p, t)| apply(detach(p, t))),
            1 => (tab, prop_oneof![Just(""), Just("p2")]).prop_map(|(t, s)| apply(adopt(t, s))),
            2 => Just(Move::Undo),
            1 => Just(Move::Redo),
        ]
    }

    fn play(
        history: &mut LayoutHistory,
        step: Move,
    ) {
        match step {
            Move::Apply(command) => drop(history.apply(*command)),
            Move::Undo => drop(history.undo()),
            Move::Redo => drop(history.redo()),
        }
    }

    fn shows_only_docked_tabs(layout: &Layout) -> bool {
        let mut spaces = ["", "p2"].iter();
        spaces.all(|space| {
            let showing = layout.showing(space).map(Tab::id);
            showing.is_none_or(|tab| !layout.is_floating(tab))
        })
    }

    proptest! {
        #[test]
        fn no_sequence_shows_a_floating_tab(moves in proptest::collection::vec(any_move(), 1..60)) {
            let mut history = LayoutHistory::default();
            for step in moves {
                play(&mut history, step.clone());
                let layout = history.layout();
                prop_assert_eq!(layout.validate(), Ok(()), "{:?}", step);
                prop_assert!(shows_only_docked_tabs(layout), "{:?}", step);
            }
        }
    }
}

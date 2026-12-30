use protocol::PaneId;

use crate::error::Result;
use crate::layout::command::Command;
use crate::layout::history::layout_history::LayoutHistory;
use crate::layout::history::layout_history::turn_back::hand_down;
use crate::layout::history::undo_step::UndoStep;

impl LayoutHistory {
    pub fn withdraw(
        &mut self,
        pane: &PaneId,
    ) -> Result<()> {
        let close = Command::ClosePane { pane: pane.clone() };
        if self.current.check_loose(pane).is_err() {
            return self.apply(close);
        }
        let opened = |step: &UndoStep| !step.arrangement.pane_ids().contains(pane);
        let opened_last = self.undo.back().is_some_and(opened);
        let Some(step) = self.undo.pop_back().filter(|_| opened_last) else {
            return self.apply(close);
        };
        match self.current.swap_arrangement(step) {
            Ok(mut inverse) => hand_down(&mut self.undo, &mut inverse),
            Err(step) => {
                self.undo.push_back(step);
                return self.apply(close);
            },
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use crate::error::Error;
    use crate::test_support::fixed_fixtures::{fix, strip};
    use crate::test_support::group_fixtures::{fixture, open_cmd};
    use crate::test_support::tab_fixtures::editor;
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use crate::identity::tab_id::TabId;
    use crate::layout::command::Command;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::tab::pane_instance::PaneInstance;

    fn id(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    fn open(name: &str) -> Command {
        let instance = PaneInstance {
            pane_id: id(name),
            type_id: PaneTypeId::new(PaneTypeId::CHAT).unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        };
        Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        }
    }

    fn focus(name: &str) -> Command {
        Command::FocusPane { pane: id(name) }
    }

    fn add() -> Command {
        Command::AddTab {
            id: TabId(1),
            title: "t1".to_owned(),
            space: crate::SpaceId::default(),
        }
    }

    fn history_of(after: Vec<Command>) -> LayoutHistory {
        let mut history = LayoutHistory::default();
        let before = [add(), open("a"), open("b"), focus("a")];
        for command in before.into_iter().chain(after) {
            history.apply(command).unwrap();
        }
        history
    }

    #[test]
    fn withdrawing_returns_to_the_focus_before_the_open_or_closes_an_older_pane() {
        let cases = [
            ("the last open", vec![open("c")], "a", false),
            ("an older open", vec![open("c"), open("d")], "d", true),
        ];
        for (name, after, focused, undo_brings_it_back) in cases {
            let mut history = history_of(after);
            history.withdraw(&id("c")).unwrap();
            let tab = history.layout().tab(TabId(1)).unwrap();
            assert_eq!(tab.focused(), Some(&id(focused)), "{name}: focus");
            assert!(history.layout().pane(&id("c")).is_none(), "{name}: gone");
            history.undo();
            let back = history.layout().pane(&id("c")).is_some();
            assert_eq!(back, undo_brings_it_back, "{name}: undo");
        }
    }

    fn over_the_fixture(commands: Vec<Command>) -> LayoutHistory {
        let mut history = LayoutHistory::new(fixture());
        for command in commands {
            history.apply(command).unwrap();
        }
        history
    }

    #[test]
    fn a_fixed_tab_is_not_withdrawn_and_keeps_its_undo_step() {
        let opened = open_cmd(editor("n"), ("A", Some(0)));
        let mut history = over_the_fixture(vec![opened, fix("n")]);
        assert_eq!(history.withdraw(&id("n")), Err(Error::Fixed(id("n"))));
        assert_eq!(strip(history.layout()), "=n a b c");
        assert!(history.can_undo(), "nothing was forgotten");
    }

    #[test]
    fn withdrawing_another_pane_keeps_the_fixed_tab() {
        let opened = open_cmd(editor("n"), ("A", None));
        let mut history = over_the_fixture(vec![opened, fix("b")]);
        history.withdraw(&id("n")).unwrap();
        history.layout().validate().unwrap();
        assert_eq!(strip(history.layout()), "=b a c");
    }
}

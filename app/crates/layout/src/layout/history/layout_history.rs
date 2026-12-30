use std::collections::{BTreeMap, VecDeque};

use crate::error::Result;
use crate::identity::space_id::SpaceId;
use crate::layout::Layout;
use crate::layout::command::Command;
use crate::layout::history::arrangement::Arrangement;
use crate::layout::history::layout_history::turn_back::turn_back;
use crate::layout::history::undo_step::UndoStep;
use crate::layout::tab::pane_instance::PaneInstance;

mod adopt;
mod turn_back;
mod withdraw;

pub const MAX_UNDO_STEPS: usize = 64;

pub const MAX_PARKED_PANES: usize = 256;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct LayoutHistory {
    current: Layout,
    undo: VecDeque<UndoStep>,
    redo: VecDeque<UndoStep>,
}

impl LayoutHistory {
    #[must_use]
    pub fn new(layout: Layout) -> Self {
        Self {
            current: layout,
            undo: VecDeque::new(),
            redo: VecDeque::new(),
        }
    }

    #[must_use]
    pub fn layout(&self) -> &Layout {
        &self.current
    }

    #[must_use]
    pub fn can_undo(&self) -> bool {
        !self.undo.is_empty()
    }

    #[must_use]
    pub fn can_redo(&self) -> bool {
        !self.redo.is_empty()
    }

    pub fn apply(
        &mut self,
        command: Command,
    ) -> Result<()> {
        let before = command.is_structural().then(|| self.current.arrangement());
        let adopted = match &command {
            Command::AdoptSpace { tab, space } => {
                let held = self.current.tab(*tab);
                held.map(|held| (*tab, SpaceId::new(held.space()), space.clone()))
            },
            _ => None,
        };
        let removed = self.current.execute(command)?;
        if let Some((tab, from, to)) = adopted {
            self.carry_adoption(tab, (&from, &to));
        }
        if let Some(before) = before {
            self.record(before, removed);
        }
        Ok(())
    }

    fn record(
        &mut self,
        before: Arrangement,
        removed: Vec<PaneInstance>,
    ) {
        if removed.is_empty() && self.current.arrangement() == before {
            return;
        }
        let parked: BTreeMap<_, _> = removed
            .into_iter()
            .map(|instance| (instance.pane_id.clone(), instance))
            .collect();
        let spaces = before.spaces_changed_in(&self.current.arrangement());
        self.undo.push_back(UndoStep {
            arrangement: before,
            parked,
            spaces,
        });
        self.redo.clear();
        self.trim();
    }

    fn parked_total(&self) -> usize {
        self.undo
            .iter()
            .chain(&self.redo)
            .map(|step| step.parked.len())
            .sum()
    }

    fn trim(&mut self) {
        while self.over_budget() && self.drop_oldest() {}
    }

    fn over_budget(&self) -> bool {
        self.undo.len() > MAX_UNDO_STEPS || self.parked_total() > MAX_PARKED_PANES
    }

    fn drop_oldest(&mut self) -> bool {
        self.undo
            .pop_front()
            .or_else(|| self.redo.pop_front())
            .is_some()
    }

    pub fn undo(&mut self) -> bool {
        let Some(inverse) = turn_back(&mut self.undo, &mut self.current) else {
            return false;
        };
        self.redo.push_back(inverse);
        self.trim();
        true
    }

    pub fn redo(&mut self) -> bool {
        let Some(inverse) = turn_back(&mut self.redo, &mut self.current) else {
            return false;
        };
        self.undo.push_back(inverse);
        self.trim();
        true
    }
}

#[cfg(test)]
mod tests {
    use crate::ide::pane_group::narrow::Narrow;
    use crate::ide::presentation::sidebar_side::SidebarSide;
    use crate::layout::tree::geometry::rect::Rect;
    use crate::test_support::fixed_fixtures::{group_of, strip};
    use crate::test_support::group_fixtures::{fixture, open_cmd};
    use crate::test_support::tab_fixtures::editor;
    use protocol::{PaneId, PaneState, PaneTypeId, Params};
    use serde_json::json;

    use super::*;
    use crate::identity::tab_id::TabId;
    use crate::layout::tab::pane_instance::PaneInstance;
    use crate::layout::tree::edge::Edge;
    use crate::layout::tree::placement::Placement;

    fn id(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    fn instance(name: &str) -> PaneInstance {
        PaneInstance {
            pane_id: id(name),
            type_id: PaneTypeId::new(PaneTypeId::CHAT).unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        }
    }

    fn open(name: &str) -> Command {
        Command::OpenPane {
            tab: TabId(1),
            instance: instance(name),
            placement: None,
        }
    }

    fn add(tab: u64) -> Command {
        Command::AddTab {
            id: TabId(tab),
            title: format!("t{tab}"),
            space: SpaceId::default(),
        }
    }

    fn history() -> LayoutHistory {
        let mut history = LayoutHistory::default();
        for command in [add(1), open("a"), open("b")] {
            history.apply(command).unwrap();
        }
        history
    }

    fn count(
        history: &LayoutHistory,
        tab: u64,
    ) -> Option<usize> {
        history
            .layout()
            .tab(TabId(tab))
            .map(crate::layout::tab::Tab::len)
    }

    fn state(value: serde_json::Value) -> PaneState {
        PaneState::new(value).unwrap()
    }

    fn set_state(
        name: &str,
        value: serde_json::Value,
    ) -> Command {
        Command::SetPaneState {
            pane: id(name),
            state: state(value),
        }
    }

    fn move_left_of(
        pane: &str,
        target: &str,
    ) -> Command {
        let placement = Placement {
            target: id(target),
            edge: Edge::Left,
        };
        Command::MovePane {
            pane: id(pane),
            placement,
        }
    }

    fn apply_all(
        history: &mut LayoutHistory,
        commands: Vec<Command>,
    ) {
        for command in commands {
            history.apply(command).unwrap();
        }
    }

    fn fill_tab(
        layout: &mut Layout,
        tab: u64,
    ) {
        layout.apply(add(tab)).unwrap();
        for pane in 0..crate::layout::tab::MAX_PANES_PER_TAB {
            layout
                .apply(open_in(tab, &format!("p{tab}-{pane}")))
                .unwrap();
        }
    }

    fn open_in(
        tab: u64,
        name: &str,
    ) -> Command {
        Command::OpenPane {
            tab: TabId(tab),
            instance: instance(name),
            placement: None,
        }
    }

    fn rename(
        tab: u64,
        title: String,
    ) -> Command {
        Command::RenameTab {
            tab: TabId(tab),
            title,
        }
    }

    fn swap(
        a: &str,
        b: &str,
    ) -> Command {
        Command::SwapPanes { a: id(a), b: id(b) }
    }

    #[test]
    fn undo_and_redo_walk_structural_changes() {
        let mut history = history();
        let full = history.layout().clone();
        assert!(history.undo(), "undo open b");
        assert_eq!(count(&history, 1), Some(1), "one pane");
        assert!(history.can_redo(), "redo available");
        assert!(history.redo(), "redo");
        assert_eq!(history.layout(), &full, "back to full");
        assert!(!history.can_redo(), "nothing left to redo");
    }

    #[test]
    fn a_new_command_clears_redo() {
        let mut history = history();
        assert!(history.undo(), "undo");
        history.apply(open("c")).unwrap();
        assert!(!history.can_redo(), "redo cleared");
    }

    #[test]
    fn refused_commands_leave_history_alone() {
        let mut history = history();
        let before = history.clone();
        assert!(history.apply(open("a")).is_err(), "duplicate");
        assert_eq!(history, before, "unchanged");
    }

    #[test]
    fn typing_into_a_pane_is_not_an_undo_step() {
        let mut history = LayoutHistory::default();
        history.apply(add(1)).unwrap();
        history.apply(open("a")).unwrap();
        let steps = history.undo.len();
        for keystroke in 0..500 {
            let text = format!("typed {keystroke}");
            history
                .apply(set_state("a", json!({ "draft": text })))
                .unwrap();
        }
        assert_eq!(history.undo.len(), steps, "history did not grow");
        assert_eq!(history.parked_total(), 0, "nothing parked");
    }

    #[test]
    fn commands_that_change_nothing_are_not_recorded() {
        let cases = [
            ("focus", Command::FocusPane { pane: id("a") }),
            (
                "activate the active tab",
                Command::ActivateTab { tab: TabId(1) },
            ),
            (
                "move a tab to where it is",
                Command::MoveTab {
                    tab: TabId(1),
                    to_index: 0,
                },
            ),
            (
                "rename to the same title",
                Command::RenameTab {
                    tab: TabId(1),
                    title: "t1".into(),
                },
            ),
        ];
        for (name, command) in cases {
            let mut history = history();
            let steps = history.undo.len();
            history.apply(command).unwrap();
            assert_eq!(history.undo.len(), steps, "{name}");
        }
    }

    #[test]
    fn every_swap_of_panes_is_an_undo_step() {
        let mut history = history();
        let steps = history.undo.len();
        for _ in 0..2 {
            history.apply(swap("a", "b")).unwrap();
        }
        assert_eq!(history.undo.len(), steps + 2, "both swaps");
    }

    #[test]
    fn undoing_a_close_restores_the_pane_with_the_state_it_had_when_it_closed() {
        let mut history = history();
        history
            .apply(set_state("b", json!({"draft": "unsent"})))
            .unwrap();
        history.apply(Command::ClosePane { pane: id("b") }).unwrap();
        assert_eq!(count(&history, 1), Some(1), "closed");
        assert!(history.undo(), "undo the close");
        let restored = history.layout().pane(&id("b")).map(|p| p.state.clone());
        assert_eq!(
            restored,
            Some(state(json!({"draft": "unsent"}))),
            "state came back"
        );
        history.layout().validate().unwrap();
    }

    #[test]
    fn undo_keeps_the_latest_state_of_panes_that_stay_open() {
        let mut history = history();
        history.apply(Command::ClosePane { pane: id("b") }).unwrap();
        history.apply(set_state("a", json!({"scroll": 7}))).unwrap();
        assert!(history.undo(), "undo the close");
        assert_eq!(
            history.layout().pane(&id("a")).map(|p| p.state.clone()),
            Some(state(json!({"scroll": 7}))),
            "work since the close survives"
        );
    }

    #[test]
    fn closing_the_last_pane_of_a_tab_is_one_undo_step() {
        let mut history = LayoutHistory::default();
        for command in [add(1), open("a"), add(2)] {
            history.apply(command).unwrap();
        }
        let before = history.layout().clone();
        history.apply(Command::ClosePane { pane: id("a") }).unwrap();
        assert_eq!(
            history.layout().tabs().len(),
            1,
            "tab closed with its last pane"
        );
        assert!(history.undo(), "one undo");
        assert_eq!(history.layout(), &before, "pane and tab are back");
        assert!(history.redo(), "redo");
        assert!(history.layout().pane(&id("a")).is_none(), "closed again");
    }

    #[test]
    fn a_cross_tab_change_is_one_undo_step() {
        let cases = [
            (
                "detaching",
                vec![],
                Command::DetachPane {
                    pane: id("b"),
                    new_tab: TabId(2),
                    title: "b".into(),
                },
                "b",
            ),
            (
                "moving to another tab",
                vec![add(2)],
                Command::MovePaneToTab {
                    pane: id("a"),
                    to: TabId(2),
                    placement: None,
                },
                "a",
            ),
        ];
        for (name, prelude, command, moved) in cases {
            let mut history = history();
            apply_all(&mut history, prelude);
            let before = history.layout().clone();
            history.apply(command).unwrap();
            assert_eq!(history.layout().tabs().len(), 2, "{name}: two tabs");
            let holder = history
                .layout()
                .tab_of(&id(moved))
                .map(crate::layout::tab::Tab::id);
            assert_eq!(holder, Some(TabId(2)), "{name}: pane is in the other tab");
            assert!(history.undo(), "{name}: one undo");
            assert_eq!(history.layout(), &before, "{name}: back");
        }
    }

    #[test]
    fn history_is_bounded_in_steps() {
        let mut history = LayoutHistory::default();
        history.apply(add(1)).unwrap();
        for index in 0..(MAX_UNDO_STEPS + 40) {
            history.apply(rename(1, format!("title {index}"))).unwrap();
        }
        assert_eq!(history.undo.len(), MAX_UNDO_STEPS, "oldest forgotten");
        let mut undone = 0;
        while history.undo() {
            undone += 1;
        }
        assert_eq!(undone, MAX_UNDO_STEPS, "exactly the kept steps");
    }

    #[test]
    fn history_is_bounded_in_closed_panes_it_keeps_alive() {
        let mut layout = Layout::default();
        let tabs = 5_u64;
        for tab in 0..tabs {
            fill_tab(&mut layout, tab);
        }
        let mut history = LayoutHistory::new(layout);
        for tab in 0..tabs {
            history
                .apply(Command::CloseTab { tab: TabId(tab) })
                .unwrap();
        }
        assert!(
            history.parked_total() <= MAX_PARKED_PANES,
            "{}",
            history.parked_total()
        );
        assert_eq!(
            history.undo.len(),
            MAX_PARKED_PANES / crate::layout::tab::MAX_PANES_PER_TAB,
            "oldest closes forgotten"
        );
        assert!(history.undo(), "the newest close is still undoable");
    }

    #[test]
    fn a_step_that_can_no_longer_be_applied_is_dropped_not_half_applied() {
        let mut history = history();
        history.apply(Command::ClosePane { pane: id("b") }).unwrap();
        if let Some(step) = history.undo.back_mut() {
            step.parked.clear();
        }
        let before = history.layout().clone();
        let steps = history.undo.len();
        assert!(!history.undo(), "cannot restore a pane that is gone");
        assert_eq!(history.layout(), &before, "layout untouched");
        assert_eq!(
            history.undo.len(),
            steps - 1,
            "the broken step is discarded"
        );
    }

    #[test]
    fn undo_restores_focus_and_the_active_tab() {
        let mut history = history();
        history.apply(add(2)).unwrap();
        history.apply(Command::FocusPane { pane: id("a") }).unwrap();
        history.apply(move_left_of("b", "a")).unwrap();
        assert!(history.undo(), "undo the move");
        assert_eq!(
            history
                .layout()
                .showing("")
                .map(crate::layout::tab::Tab::id),
            Some(TabId(1)),
            "tab"
        );
        assert_eq!(
            history.layout().tab(TabId(1)).and_then(|t| t.focused()),
            Some(&id("a")),
            "focus"
        );
    }

    #[test]
    fn nothing_to_undo_or_redo_is_reported() {
        let mut history = LayoutHistory::new(Layout::default());
        assert!(!history.undo() && !history.redo(), "empty");
        assert!(!history.can_undo() && !history.can_redo(), "flags");
    }

    #[test]
    fn undo_and_redo_carry_a_pin_with_the_order_it_made() {
        let mut history = history();
        apply_all(
            &mut history,
            vec![add(2), Command::PinTab { tab: TabId(2) }],
        );
        let standing = |history: &LayoutHistory| {
            let tabs = history.layout().tabs().iter();
            tabs.map(|tab| (tab.id().0, tab.is_pinned()))
                .collect::<Vec<_>>()
        };
        assert!(history.undo(), "undo");
        assert_eq!(standing(&history), [(1, false), (2, false)]);
        assert!(history.redo(), "redo");
        assert_eq!(standing(&history), [(2, true), (1, false)]);
    }

    fn page(name: &str) -> PaneInstance {
        PaneInstance {
            type_id: PaneTypeId::new("ext.sample.page").unwrap(),
            params: Params::default().with("threadId", "t1").unwrap(),
            ..instance(name)
        }
    }

    fn open_onto_a(instance: PaneInstance) -> Command {
        Command::OpenPaneInGroup {
            instance,
            onto: id("a"),
            index: None,
        }
    }

    fn close(name: &str) -> Command {
        Command::ClosePane { pane: id(name) }
    }

    fn fix(name: &str) -> Command {
        Command::FixPane { pane: id(name) }
    }

    fn assert_fixed_and_loadable(
        history: &LayoutHistory,
        fixed: &str,
    ) {
        let layout = history.layout();
        assert_eq!(layout.validate(), Ok(()));
        let tab = layout.tab_of(&id("a")).unwrap();
        let group = tab.group_of(&id("a")).unwrap();
        assert_eq!(group.fixed(), Some(&id(fixed)));
    }

    #[test]
    fn undo_never_opens_a_fixed_page_a_second_time() {
        let mut history = history();
        apply_all(
            &mut history,
            vec![
                open_onto_a(page("w")),
                close("w"),
                open_onto_a(page("again")),
                fix("again"),
            ],
        );
        for press in ["the second opening", "past the close"] {
            assert!(history.undo(), "{press}");
            assert_fixed_and_loadable(&history, "again");
            assert!(
                history.layout().pane(&id("w")).is_none(),
                "{press}: one page"
            );
        }
        while history.redo() {
            assert_eq!(history.layout().validate(), Ok(()));
        }
    }

    #[test]
    fn a_step_that_would_overfill_a_tab_with_the_fixed_one_is_dropped() {
        let mut history = history();
        let room = crate::layout::tab::MAX_PANES_PER_TAB - 2;
        for index in 0..room {
            history
                .apply(open_onto_a(page_of(&format!("f{index}"))))
                .unwrap();
        }
        apply_all(
            &mut history,
            vec![close("f0"), open_onto_a(page("w")), fix("w")],
        );
        assert!(history.undo(), "opening the page");
        assert_fixed_and_loadable(&history, "w");
        assert!(!history.undo(), "the close cannot come back");
        assert_fixed_and_loadable(&history, "w");
    }

    fn page_of(name: &str) -> PaneInstance {
        PaneInstance {
            params: Params::default().with("threadId", name).unwrap(),
            ..page(name)
        }
    }

    #[test]
    fn undo_goes_on_past_a_copy_it_took_out() {
        let mut history = history();
        apply_all(
            &mut history,
            vec![
                open_onto_a(page("w")),
                open_onto_a(instance_of("x")),
                close("w"),
                open_onto_a(page("again")),
                fix("again"),
            ],
        );
        assert!(history.undo(), "opening it again");
        assert!(history.undo(), "opening x, past the close");
        assert!(history.layout().pane(&id("x")).is_none(), "x is gone");
        assert_fixed_and_loadable(&history, "again");
    }

    fn instance_of(name: &str) -> PaneInstance {
        PaneInstance {
            params: Params::default(),
            ..page(name)
        }
    }

    fn over_the_fixture(commands: Vec<Command>) -> LayoutHistory {
        let mut history = LayoutHistory::new(fixture());
        apply_all(&mut history, commands);
        history
    }

    fn pin(name: &str) -> Command {
        Command::PinPane { pane: id(name) }
    }

    fn unfix(name: &str) -> Command {
        Command::UnfixPane { pane: id(name) }
    }

    #[test]
    fn undo_and_redo_keep_the_fixed_tab_as_it_is_now() {
        let cases = [
            (
                "undoing an older close",
                vec![close("a"), fix("b")],
                "=b a c",
            ),
            (
                "undoing a later close",
                vec![fix("b"), close("a")],
                "=b a c",
            ),
            ("undoing a pin", vec![pin("c"), fix("b")], "=b a c"),
            (
                "undoing from before another was fixed",
                vec![fix("a"), close("c"), unfix("a"), fix("b")],
                "=b a c",
            ),
            (
                "undoing from after it was released",
                vec![fix("b"), close("a"), unfix("b")],
                "b a c",
            ),
        ];
        for (name, commands, expected) in cases {
            let mut history = over_the_fixture(commands);
            assert!(history.undo(), "{name}: undo");
            history.layout().validate().unwrap();
            assert_eq!(strip(history.layout()), expected, "{name}");
            assert!(history.redo(), "{name}: redo");
            history.layout().validate().unwrap();
        }
    }

    #[test]
    fn undo_never_takes_away_a_tab_fixed_after_it_was_opened() {
        let behind = Command::OpenPaneBehind {
            instance: editor("n"),
            onto: id("A"),
        };
        let mut history = over_the_fixture(vec![close("a"), behind, fix("n")]);
        assert!(history.undo(), "the close before");
        assert_eq!(strip(history.layout()), "=n a b c");
    }

    #[test]
    fn undoing_a_move_that_came_before_fixing_leaves_one_fixed_tab() {
        let opened = open_cmd(editor("n"), ("Z", None));
        let carried = Command::MovePaneToTab {
            pane: id("n"),
            to: TabId(1),
            placement: None,
        };
        let mut history = over_the_fixture(vec![opened, carried, fix("n")]);
        assert!(history.undo(), "the move");
        history.layout().validate().unwrap();
        assert_eq!(strip(history.layout()), "=n a b c");
        assert_eq!(group_of(history.layout(), "Z").tabs(), [id("z")]);
    }

    fn right_of(name: &str) -> Placement {
        Placement {
            target: id(name),
            edge: Edge::Right,
        }
    }

    #[test]
    fn a_step_that_knows_the_fixed_id_as_a_chat_is_dropped() {
        let chat = Command::OpenPane {
            tab: TabId(3),
            instance: crate::test_support::group_fixtures::chat("q"),
            placement: Some(right_of("Z")),
        };
        let reused = open_cmd(editor("q"), ("A", Some(0)));
        let commands = vec![pin("a"), chat, close("q"), reused, fix("q")];
        let mut history = over_the_fixture(commands);
        for (name, applied) in [("the reuse", true), ("the close", false), ("older", true)] {
            assert_eq!(history.undo(), applied, "{name}");
            assert_eq!(history.layout().validate(), Ok(()), "{name}");
            assert_eq!(group_of(history.layout(), "A").fixed(), Some(&id("q")));
        }
    }

    #[test]
    fn undo_keeps_what_the_page_asks_now() {
        let asked = Command::SetIdeDefaults {
            pane: id("A"),
            page_share: Some(60),
            narrow: Some(Narrow::Below),
        };
        let mut history = over_the_fixture(vec![close("a"), asked]);
        assert!(history.undo(), "the close");
        let group = group_of(history.layout(), "A");
        assert_eq!(group.chat_share(), 0.6, "share");
        let narrow = Rect {
            x: 0.0,
            y: 0.0,
            width: 600.0,
            height: 600.0,
        };
        assert_eq!(group.ide_edge_in(narrow, SidebarSide::Left), Edge::Bottom);
    }
}

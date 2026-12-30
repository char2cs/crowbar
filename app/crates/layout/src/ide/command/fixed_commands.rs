use protocol::PaneId;

use crate::error::{Error, Result};
use crate::ide::command::pin_commands::group_of;
use crate::layout::Layout;
use crate::layout::command::Command;

pub(crate) fn execute(
    layout: &mut Layout,
    command: Command,
) -> Result<()> {
    match command {
        Command::FixPane { pane } => fix(layout, &pane),
        Command::UnfixPane { pane } => unfix(layout, &pane),
        _ => Ok(()),
    }
}

fn fix(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<()> {
    let group = group_of(layout, pane)?;
    let Some(chat) = group.chat() else {
        return Err(Error::NotAChat(pane.clone()));
    };
    if chat == pane {
        return Err(Error::ChatIsNotATab(pane.clone()));
    }
    if let Some(other) = group.fixed().filter(|fixed| *fixed != pane) {
        return Err(Error::Fixed(other.clone()));
    }
    group.fix(pane);
    Ok(())
}

fn unfix(
    layout: &mut Layout,
    pane: &PaneId,
) -> Result<()> {
    group_of(layout, pane)?.unfix(pane);
    Ok(())
}

#[cfg(test)]
mod tests {
    use protocol::{PaneId, PaneState, PaneTypeId, Params};

    use crate::error::Error;
    use crate::ide::pane_group::PaneGroup;
    use crate::ide::pane_group::close_scope::CloseScope;
    use crate::identity::tab_id::TabId;
    use crate::layout::Layout;
    use crate::layout::command::Command;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::stored::model::{load, store};
    use crate::layout::tab::Tab;
    use crate::layout::tab::pane_instance::PaneInstance;
    use crate::layout::tree::edge::Edge;
    use crate::layout::tree::placement::Placement;
    use crate::test_support::group_fixtures::{self, apply, fixture};
    use crate::test_support::tab_fixtures::{at, editor, id};

    fn fix(name: &str) -> Command {
        Command::FixPane { pane: id(name) }
    }

    fn unfix(name: &str) -> Command {
        Command::UnfixPane { pane: id(name) }
    }

    fn close(name: &str) -> Command {
        Command::ClosePane { pane: id(name) }
    }

    fn close_many(names: &[&str]) -> Command {
        Command::ClosePanes {
            panes: names.iter().map(|name| id(name)).collect(),
        }
    }

    fn reorder(
        name: &str,
        index: usize,
    ) -> Command {
        Command::ReorderPane {
            pane: id(name),
            index,
        }
    }

    fn swap(
        a: &str,
        b: &str,
    ) -> Command {
        Command::SwapPanes { a: id(a), b: id(b) }
    }

    fn move_beside(
        name: &str,
        target: &str,
    ) -> Command {
        Command::MovePane {
            pane: id(name),
            placement: at(target, Edge::Left),
        }
    }

    fn carry(
        name: &str,
        to: u64,
    ) -> Command {
        Command::MovePaneToTab {
            pane: id(name),
            to: TabId(to),
            placement: None,
        }
    }

    fn detach(name: &str) -> Command {
        Command::DetachPane {
            pane: id(name),
            new_tab: TabId(9),
            title: String::new(),
        }
    }

    fn open_in(
        instance: PaneInstance,
        index: usize,
    ) -> Command {
        Command::OpenPaneInGroup {
            instance,
            onto: id("A"),
            index: Some(index),
        }
    }

    fn open_pane(
        tab: u64,
        instance: PaneInstance,
        placement: Option<Placement>,
    ) -> Command {
        Command::OpenPane {
            tab: TabId(tab),
            instance,
            placement,
        }
    }

    fn drawing(name: &str) -> PaneInstance {
        PaneInstance {
            pane_id: id(name),
            type_id: PaneTypeId::new("ext.sample.drawing").unwrap(),
            params: Params::default().with("threadId", "t1").unwrap(),
            state: PaneState::default(),
        }
    }

    fn with_fixed_b() -> Layout {
        let mut layout = fixture();
        apply(&mut layout, fix("b"));
        layout
    }

    fn group_of<'a>(
        layout: &'a Layout,
        name: &str,
    ) -> &'a PaneGroup {
        let pane = id(name);
        layout.tab_of(&pane).unwrap().group_of(&pane).unwrap()
    }

    fn strip(layout: &Layout) -> String {
        let group = group_of(layout, "A");
        let written = |pane: &PaneId| match (group.fixed() == Some(pane), group.is_pinned(pane)) {
            (true, _) => format!("={pane}"),
            (false, true) => format!("[{pane}]"),
            (false, false) => pane.to_string(),
        };
        group
            .tabs()
            .iter()
            .map(written)
            .collect::<Vec<_>>()
            .join(" ")
    }

    #[test]
    fn fixing_puts_the_tab_first_and_pinned_without_changing_what_is_shown() {
        let cases = [
            ("a loose one", vec![fix("b")], "=b a c"),
            ("behind a pinned one", vec![pin("c"), fix("b")], "=b [c] a"),
            (
                "a pinned one",
                vec![pin("c"), pin("b"), fix("b")],
                "=b [c] a",
            ),
            ("twice", vec![fix("b"), fix("b")], "=b a c"),
            ("released", vec![fix("b"), unfix("b")], "b a c"),
            (
                "released behind the pinned ones",
                vec![pin("c"), fix("b"), unfix("b")],
                "[c] b a",
            ),
            ("releasing a loose one", vec![unfix("a")], "a b c"),
            (
                "another after release",
                vec![fix("b"), unfix("b"), fix("c")],
                "=c b a",
            ),
        ];
        for (name, commands, expected) in cases {
            let mut layout = fixture();
            apply_all(&mut layout, commands);
            assert_eq!(strip(&layout), expected, "{name}");
            assert_eq!(
                group_of(&layout, "A").active_tab(),
                Some(&id("c")),
                "{name}"
            );
        }
    }

    fn apply_all(
        layout: &mut Layout,
        commands: Vec<Command>,
    ) {
        for command in commands {
            apply(layout, command);
        }
    }

    fn pin(name: &str) -> Command {
        Command::PinPane { pane: id(name) }
    }

    #[test]
    fn what_cannot_be_fixed_or_released_is_refused() {
        let cases = [
            ("a second one", fix("c"), Error::Fixed(id("b"))),
            ("a chat", fix("D"), Error::ChatIsNotATab(id("D"))),
            ("unknown", fix("zz"), Error::PaneNotFound(id("zz"))),
            (
                "release unknown",
                unfix("zz"),
                Error::PaneNotFound(id("zz")),
            ),
        ];
        for (name, command, error) in cases {
            let mut layout = with_fixed_b();
            let before = layout.clone();
            assert_eq!(layout.apply(command), Err(error), "{name}");
            assert_eq!(layout, before, "{name}: unchanged");
        }
    }

    #[test]
    fn a_tab_that_stands_in_no_chat_cannot_be_fixed() {
        let mut layout = fixture();
        let settings = PaneInstance {
            type_id: PaneTypeId::new(PaneTypeId::SETTINGS).unwrap(),
            ..editor("s")
        };
        apply(
            &mut layout,
            open_pane(3, settings, Some(at("Z", Edge::Right))),
        );
        assert_eq!(layout.apply(fix("s")), Err(Error::NotAChat(id("s"))));
    }

    #[test]
    fn a_fixed_tab_cannot_be_closed_unpinned_moved_or_swapped() {
        let cases = [
            ("closed", close("b")),
            ("unpinned", Command::UnpinPane { pane: id("b") }),
            ("reordered", reorder("b", 2)),
            ("previewed", Command::PreviewPane { pane: id("b") }),
            ("swapped away", swap("b", "a")),
            ("swapped onto", swap("a", "b")),
            ("swapped into another group", swap("b", "f")),
            ("split off", move_beside("b", "D")),
            ("moved to another tab", carry("b", 3)),
        ];
        for (name, command) in cases {
            let mut layout = with_fixed_b();
            let before = layout.clone();
            assert_eq!(layout.apply(command), Err(Error::Fixed(id("b"))), "{name}");
            assert_eq!(layout, before, "{name}: unchanged");
        }
        let mut layout = with_fixed_b();
        assert_eq!(layout.apply(detach("b")), Err(Error::NotAChat(id("b"))));
    }

    #[test]
    fn nothing_gets_in_front_of_a_fixed_tab() {
        let cases = [
            ("a loose tab dragged there", reorder("c", 0), "=b c a"),
            ("a pinned tab dragged there", pin("c"), "=b [c] a"),
            ("a tab opened there", open_in(editor("n"), 0), "=b n a c"),
            ("pinning it again", pin("b"), "=b a c"),
        ];
        for (name, command, expected) in cases {
            let mut layout = with_fixed_b();
            apply(&mut layout, command);
            assert_eq!(strip(&layout), expected, "{name}");
        }
        let mut layout = with_fixed_b();
        apply(&mut layout, pin("c"));
        apply(&mut layout, reorder("c", 0));
        assert_eq!(strip(&layout), "=b [c] a", "a pinned tab dragged first");
    }

    #[test]
    fn closing_many_leaves_the_fixed_tab() {
        for scope in [CloseScope::Others, CloseScope::ToRight, CloseScope::All] {
            let layout = with_fixed_b();
            let closable = group_of(&layout, "A").closable(&id("b"), scope);
            assert_eq!(closable, [id("a"), id("c")], "{scope:?}");
        }
        let mut layout = with_fixed_b();
        let all = close_many(&["a", "b", "c"]);
        assert_eq!(layout.closed_by(&all), [id("a"), id("c")], "announced");
        assert_eq!(layout.closed_by(&close("b")), [], "a refused close");
        apply(&mut layout, all);
        assert_eq!(strip(&layout), "=b", "it stays");
        let group = group_of(&layout, "A");
        assert_eq!(group.active_tab(), Some(&id("b")), "and is shown");
    }

    #[test]
    fn a_fixed_tab_closes_with_its_chat() {
        let cases = [
            ("the chat", close("A")),
            ("the chat listed after it", close_many(&["b", "A"])),
            ("the chat listed before it", close_many(&["A", "b"])),
            ("the tab of the window", Command::CloseTab { tab: TabId(1) }),
        ];
        for (name, command) in cases {
            let mut layout = with_fixed_b();
            assert!(layout.closed_by(&command).contains(&id("b")), "{name}");
            apply(&mut layout, command);
            assert!(layout.pane(&id("b")).is_none(), "{name}");
        }
    }

    #[test]
    fn a_fixed_tab_goes_where_its_chat_goes() {
        let cases = [
            ("split off", move_beside("A", "E")),
            ("to another tab", carry("A", 3)),
            ("to a tab of its own", detach("A")),
            ("in exchange for another chat", swap("A", "E")),
        ];
        for (name, command) in cases {
            let mut layout = with_fixed_b();
            apply(&mut layout, command);
            assert_eq!(strip(&layout), "=b a c", "{name}");
        }
    }

    #[test]
    fn opening_what_is_fixed_shows_it_where_it_is() {
        let cases = [
            ("in its own tab", 1, Some(at("E", Edge::Left))),
            ("from another tab", 3, None),
        ];
        for (name, tab, placement) in cases {
            let mut layout = fixture();
            apply(&mut layout, open_in(drawing("w"), 0));
            apply(&mut layout, fix("w"));
            apply(&mut layout, Command::FocusPane { pane: id("z") });
            apply(&mut layout, open_pane(tab, drawing("copy"), placement));
            assert_eq!(strip(&layout), "=w a b c", "{name}");
            let focused = layout.showing("").and_then(Tab::focused);
            assert_eq!(focused, Some(&id("w")), "{name}");
        }
    }

    fn history(commands: Vec<Command>) -> LayoutHistory {
        let mut history = LayoutHistory::new(fixture());
        for command in commands {
            history.apply(command).unwrap();
        }
        history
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
            let mut history = history(commands);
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
        let mut history = history(vec![close("a"), behind, fix("n")]);
        assert!(history.undo(), "the close before");
        assert_eq!(strip(history.layout()), "=n a b c");
    }

    #[test]
    fn undoing_a_move_that_came_before_fixing_leaves_one_fixed_tab() {
        let opened = Command::OpenPaneInGroup {
            instance: editor("n"),
            onto: id("Z"),
            index: None,
        };
        let mut history = history(vec![opened, carry("n", 1), fix("n")]);
        assert!(history.undo(), "the move");
        history.layout().validate().unwrap();
        assert_eq!(strip(history.layout()), "=n a b c");
        assert_eq!(group_of(history.layout(), "Z").tabs(), [id("z")]);
    }

    #[test]
    fn a_step_that_knows_the_fixed_id_as_a_chat_is_dropped() {
        let chat = open_pane(3, group_fixtures::chat("q"), Some(at("Z", Edge::Right)));
        let reused = open_in(editor("q"), 0);
        let commands = vec![reorder("a", 2), chat, close("q"), reused, fix("q")];
        let mut history = history(commands);
        for name in ["the reuse of the id", "past the close", "the oldest"] {
            assert!(history.undo(), "{name}");
            history.layout().validate().unwrap();
            assert_eq!(
                group_of(history.layout(), "A").fixed(),
                Some(&id("q")),
                "{name}"
            );
        }
        assert!(!history.undo(), "one step was dropped");
    }

    #[test]
    fn a_fixed_tab_is_not_withdrawn() {
        let mut history = history(vec![open_in(editor("n"), 0), fix("n")]);
        assert_eq!(history.withdraw(&id("n")), Err(Error::Fixed(id("n"))));
        assert_eq!(strip(history.layout()), "=n a b c");
    }

    #[test]
    fn withdrawing_another_pane_keeps_the_fixed_tab() {
        let mut history = history(vec![open_in(editor("n"), 3), fix("b")]);
        history.withdraw(&id("n")).unwrap();
        history.layout().validate().unwrap();
        assert_eq!(strip(history.layout()), "=b a c");
    }

    #[test]
    fn a_fixed_tab_survives_the_stored_form() {
        let layout = with_fixed_b();
        let bytes = store(&layout, &[]).unwrap();
        let loaded = load(&bytes).unwrap();
        assert_eq!(loaded.layout(), &layout, "round trip");
        assert_eq!(strip(loaded.layout()), "=b a c");
    }

    #[test]
    fn a_stored_fixed_tab_out_of_place_is_refused() {
        let cases = [("not first", "c"), ("not a tab", "D"), ("a stranger", "zz")];
        for (name, fixed) in cases {
            let layout = with_fixed_b();
            let written = String::from_utf8(store(&layout, &[]).unwrap()).unwrap();
            let broken = written.replace("\"fixed\":\"b\"", &format!("\"fixed\":\"{fixed}\""));
            assert!(load(broken.as_bytes()).is_err(), "{name}");
        }
    }

    #[test]
    fn a_layout_stored_before_fixed_tabs_has_none() {
        let layout = fixture();
        let written = String::from_utf8(store(&layout, &[]).unwrap()).unwrap();
        assert!(!written.contains("fixed"), "{written}");
        let loaded = load(written.as_bytes()).unwrap();
        assert_eq!(group_of(loaded.layout(), "A").fixed(), None);
    }
}

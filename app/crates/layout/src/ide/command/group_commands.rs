use protocol::PaneId;

use crate::error::{Error, Result};
use crate::ide::command::home::Home;
use crate::layout::Layout;
use crate::layout::command::Command;
use crate::layout::command::pane_commands;
use crate::layout::tab::Tab;
use crate::layout::tab::pane_instance::PaneInstance;

type Seat<'a> = (&'a PaneId, Option<usize>);

pub(crate) fn execute(
    layout: &mut Layout,
    command: Command,
) -> Result<()> {
    match command {
        Command::OpenPaneInGroup {
            instance,
            onto,
            index,
        } => open(layout, instance, (&onto, index)),
        Command::OpenPaneBehind { instance, onto } => open_behind(layout, instance, &onto),
        Command::ReorderPane { pane, index } => reorder(layout, &pane, index),
        _ => Ok(()),
    }
}

fn open(
    layout: &mut Layout,
    instance: PaneInstance,
    onto: Seat<'_>,
) -> Result<()> {
    let home = match Home::of(layout, &instance, onto.0)? {
        Home::Held(existing) => return pane_commands::focus(layout, &existing),
        Home::Tab(home) => home,
    };
    tab_at(layout, home, onto.0)?.open_in_group(instance, onto)?;
    layout.show_at(home);
    Ok(())
}

fn open_behind(
    layout: &mut Layout,
    instance: PaneInstance,
    onto: &PaneId,
) -> Result<()> {
    match Home::of(layout, &instance, onto)? {
        Home::Held(_) => Ok(()),
        Home::Tab(home) => tab_at(layout, home, onto)?.open_in_group_behind(instance, onto),
    }
}

fn tab_at<'a>(
    layout: &'a mut Layout,
    home: usize,
    onto: &PaneId,
) -> Result<&'a mut Tab> {
    layout
        .tabs
        .get_mut(home)
        .ok_or_else(|| Error::PaneNotFound(onto.clone()))
}

fn reorder(
    layout: &mut Layout,
    pane: &PaneId,
    index: usize,
) -> Result<()> {
    let home = layout.index_of_pane(pane)?;
    let tab = layout
        .tabs
        .get_mut(home)
        .ok_or_else(|| Error::PaneNotFound(pane.clone()))?;
    tab.reorder(pane, index)?;
    layout.show_at(home);
    Ok(())
}

#[cfg(test)]
mod tests {
    use protocol::Params;

    use super::*;
    use crate::ide::presentation::editor_view::EditorView;
    use crate::identity::space_id::SpaceId;
    use crate::identity::tab_id::TabId;
    use crate::layout::history::layout_history::LayoutHistory;
    use crate::layout::tree::edge::Edge;
    use crate::layout::tree::placement::Placement;
    use crate::test_support::group_fixtures::{
        SCREEN, add_tab, apply, chat, close, fixture, focus, focused, open_cmd, open_in, refuses,
        reorder_cmd, shown_tab, split, stack, strips,
    };
    use crate::test_support::tab_fixtures::{at, editor as pane, id};

    #[test]
    fn a_chat_never_becomes_an_editor_tab() {
        let opening = open_cmd(chat("q"), ("a", None));
        refuses(
            opening,
            &Error::ChatIsNotATab(id("q")),
            "opened onto a group",
        );
        let mut layout = fixture();
        let beside = Command::OpenPane {
            tab: TabId(3),
            instance: chat("q"),
            placement: Some(at("z", Edge::Right)),
        };
        apply(&mut layout, beside);
        let before = layout.clone();
        assert_eq!(
            layout.apply(reorder_cmd("q", 0)),
            Err(Error::ChatIsNotATab(id("q"))),
            "reordered as a tab"
        );
        assert_eq!(layout, before, "unchanged");
    }

    #[test]
    fn groups_are_counted_and_found_by_any_member() {
        let layout = fixture();
        let tab = layout.tab(TabId(1)).unwrap();
        assert_eq!((tab.group_count(), tab.len()), (3, 9), "places and panes");
        let stacked = tab.group_of(&id("b")).unwrap();
        assert_eq!(stacked.tabs(), [id("a"), id("b"), id("c")], "strip order");
        assert_eq!(stacked.active_tab(), Some(&id("c")), "shown");
        assert!(tab.group_of(&id("x")).is_none(), "another tab's pane");
        assert_eq!(tab.pane_ids().len(), 9, "hidden panes are listed too");
        assert_eq!(tab.layout(SCREEN).len(), 3, "one slot per group");
    }

    struct Placed {
        name: &'static str,
        onto: &'static str,
        index: Option<usize>,
        strip: &'static str,
    }

    const PLACED: &[Placed] = &[
        Placed {
            name: "end",
            onto: "a",
            index: None,
            strip: "a b c n*",
        },
        Placed {
            name: "front",
            onto: "b",
            index: Some(0),
            strip: "n* a b c",
        },
        Placed {
            name: "middle",
            onto: "c",
            index: Some(2),
            strip: "a b n* c",
        },
        Placed {
            name: "explicit end",
            onto: "a",
            index: Some(3),
            strip: "a b c n*",
        },
        Placed {
            name: "onto a single",
            onto: "d",
            index: None,
            strip: "d n*",
        },
    ];

    #[test]
    fn a_pane_opens_at_the_requested_place_of_a_strip_and_is_shown() {
        for case in PLACED {
            let mut layout = fixture();
            open_in(&mut layout, "n", (case.onto, case.index));
            let all = strips(&layout, 1);
            let strip = all.iter().find(|strip| strip.contains('n')).unwrap();
            assert_eq!(strip, case.strip, "{}", case.name);
            assert_eq!(focused(&layout), "n", "{}: focused", case.name);
        }
    }

    #[test]
    fn opening_into_a_group_of_another_tab_shows_that_tab() {
        let mut layout = fixture();
        stack(&mut layout, "n", "z");
        assert_eq!(strips(&layout, 3), ["z n*"], "joined");
        assert_eq!(shown_tab(&layout), Some(TabId(3)), "tab shown");
    }

    fn opened_behind(onto: &str) -> Layout {
        let mut layout = fixture();
        let behind = Command::OpenPaneBehind {
            instance: pane("n"),
            onto: id(onto),
        };
        apply(&mut layout, behind);
        layout
    }

    #[test]
    fn a_pane_opened_behind_joins_the_end_of_its_strip_and_selects_nothing() {
        let cases = [("a", 1, "a b c* n"), ("d", 1, "d* n"), ("z", 3, "z* n")];
        for (onto, tab, strip) in cases {
            let layout = opened_behind(onto);
            let all = strips(&layout, tab);
            let joined = all.iter().find(|written| written.contains('n'));
            assert_eq!(joined.map(String::as_str), Some(strip), "{onto}");
            assert_eq!(focused(&layout), "c", "{onto}: focus kept");
            assert_eq!(shown_tab(&layout), Some(TabId(1)), "{onto}: tab kept");
        }
    }

    fn opens_and_closes_behind(layout: &mut Layout) -> Layout {
        let behind = Command::OpenPaneBehind {
            instance: pane("n"),
            onto: id("chat"),
        };
        apply(layout, behind);
        let opened = layout.clone();
        close(layout, "n");
        opened
    }

    fn view(view: EditorView) -> Command {
        Command::SetEditorView {
            pane: id("chat"),
            view,
        }
    }

    fn arranged(commands: &[Command]) -> Layout {
        let mut layout = chat_with_editor_tab();
        for command in commands {
            apply(&mut layout, command.clone());
        }
        layout
    }

    fn shown(tab: &Tab) -> (Option<PaneId>, Option<PaneId>, bool) {
        let group = tab.group_of(&id("chat")).unwrap();
        let open = group.editor_open();
        (group.active_tab().cloned(), group.shown().cloned(), open)
    }

    #[test]
    fn a_pane_opened_behind_and_closed_again_leaves_everything_as_the_user_had_it() {
        let cases: [(&str, &[Command]); 4] = [
            ("in the editor tab", &[]),
            ("in the chat", &[Command::FocusPane { pane: id("chat") }]),
            ("with the editor shut", &[view(EditorView::Closed)]),
            ("on the menu", &[Command::ShowIdeMenu { pane: id("chat") }]),
        ];
        for (name, arrange) in cases {
            let mut layout = arranged(arrange);
            let before = layout.clone();
            let opened = opens_and_closes_behind(&mut layout);
            assert_eq!(layout, before, "{name}");
            let (was, is) = (&before.tabs[0], &opened.tabs[0]);
            assert_eq!(is.focused(), was.focused(), "{name}");
            assert_eq!(shown(is), shown(was), "{name}");
        }
    }

    #[test]
    fn the_first_tab_of_an_editor_that_is_shut_is_the_one_it_will_open_on() {
        let mut layout = chat_with_editor_tab();
        close(&mut layout, "e");
        apply(&mut layout, view(EditorView::Closed));
        let before = layout.clone();
        let opened = opens_and_closes_behind(&mut layout);
        let group = opened.tabs[0].group_of(&id("n")).unwrap();
        assert_eq!(group.active_tab(), Some(&id("n")));
        assert!(!group.editor_open() && group.chat_selected());
        assert_eq!(focused(&opened), "chat");
        assert_eq!(layout, before, "and it leaves no trace");
    }

    fn chat_with_editor_tab() -> Layout {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: SpaceId::default(),
        };
        apply(&mut layout, add);
        let host = Command::OpenPane {
            tab: TabId(1),
            instance: chat("chat"),
            placement: None,
        };
        apply(&mut layout, host);
        let tab = Command::OpenPaneInGroup {
            instance: pane("e"),
            onto: id("chat"),
            index: None,
        };
        apply(&mut layout, tab);
        layout
    }

    struct Refused {
        name: &'static str,
        new: &'static str,
        onto: &'static str,
        index: Option<usize>,
        error: fn() -> Error,
    }

    const REFUSED: &[Refused] = &[
        Refused {
            name: "unknown group",
            new: "n",
            onto: "zz",
            index: None,
            error: || Error::PaneNotFound(id("zz")),
        },
        Refused {
            name: "index past the end",
            new: "n",
            onto: "a",
            index: Some(4),
            error: || Error::IndexOutOfRange { index: 4, len: 3 },
        },
        Refused {
            name: "same pane id",
            new: "b",
            onto: "a",
            index: None,
            error: || Error::DuplicatePane(id("b")),
        },
        Refused {
            name: "same id in another tab",
            new: "x",
            onto: "a",
            index: None,
            error: || Error::DuplicatePane(id("x")),
        },
        Refused {
            name: "index past the end of a single",
            new: "n",
            onto: "d",
            index: Some(2),
            error: || Error::IndexOutOfRange { index: 2, len: 1 },
        },
    ];

    #[test]
    fn opening_into_a_group_is_refused_without_changes() {
        for case in REFUSED {
            let mut instance = pane(case.new);
            instance.params = Params::default().with("terminalId", "fresh").unwrap();
            let command = open_cmd(instance, (case.onto, case.index));
            refuses(command, &(case.error)(), case.name);
        }
    }

    #[test]
    fn a_tab_stops_at_its_pane_limit_inside_groups_too() {
        let mut layout = Layout::default();
        add_tab(&mut layout, 1);
        split(&mut layout, 1, "p0");
        for index in 1..crate::layout::tab::MAX_PANES_PER_TAB {
            stack(&mut layout, &format!("p{index}"), "p0");
        }
        let before = layout.clone();
        let command = Command::OpenPaneInGroup {
            instance: pane("more"),
            onto: id("p0"),
            index: None,
        };
        let error = layout.apply(command).unwrap_err();
        assert!(matches!(error, Error::TooManyPanes { .. }), "{error:?}");
        assert_eq!(layout, before, "unchanged");
    }

    #[test]
    fn focusing_a_hidden_member_shows_it_and_leaves_other_groups_alone() {
        let mut layout = fixture();
        focus(&mut layout, "a");
        assert_eq!(strips(&layout, 1), ["a* b c", "d*", "e f*"], "strips");
        focus(&mut layout, "y");
        assert_eq!(strips(&layout, 2), ["x y*"], "other tab");
        assert_eq!(shown_tab(&layout), Some(TabId(2)), "its tab");
    }

    struct Moved {
        name: &'static str,
        pane: &'static str,
        index: usize,
        strips: &'static [&'static str],
    }

    const MOVED: &[Moved] = &[
        Moved {
            name: "to the front",
            pane: "c",
            index: 0,
            strips: &["c* a b", "d*", "e f*"],
        },
        Moved {
            name: "to the end",
            pane: "a",
            index: 2,
            strips: &["b c a*", "d*", "e f*"],
        },
        Moved {
            name: "in the middle",
            pane: "a",
            index: 1,
            strips: &["b a* c", "d*", "e f*"],
        },
        Moved {
            name: "same place",
            pane: "b",
            index: 1,
            strips: &["a b* c", "d*", "e f*"],
        },
    ];

    #[test]
    fn a_pane_reorders_inside_its_strip() {
        for case in MOVED {
            let mut layout = fixture();
            apply(&mut layout, reorder_cmd(case.pane, case.index));
            assert_eq!(strips(&layout, 1), case.strips, "{}", case.name);
            assert_eq!(focused(&layout), case.pane, "{}: focus", case.name);
        }
    }

    #[test]
    fn reordering_is_refused_without_changes() {
        let cases = [
            ("unknown pane", "zz", 0, Error::PaneNotFound(id("zz"))),
            (
                "index past the others",
                "a",
                3,
                Error::IndexOutOfRange { index: 3, len: 2 },
            ),
        ];
        for (name, pane, index, error) in cases {
            refuses(reorder_cmd(pane, index), &error, name);
        }
    }

    fn undoable() -> Vec<Command> {
        let below_a = Placement {
            target: id("A"),
            edge: Edge::Bottom,
        };
        vec![
            Command::OpenPaneInGroup {
                instance: pane("n"),
                onto: id("a"),
                index: Some(1),
            },
            reorder_cmd("a", 2),
            Command::ClosePane { pane: id("b") },
            Command::MovePane {
                pane: id("D"),
                placement: below_a,
            },
        ]
    }

    #[test]
    fn every_strip_command_is_one_undo_step_that_restores_the_strips_and_focus() {
        for command in undoable() {
            let mut history = LayoutHistory::new(fixture());
            let before = history.layout().clone();
            history.apply(command.clone()).unwrap();
            let after = history.layout().clone();
            assert_ne!(after, before, "{command:?}: changed");
            assert!(history.undo(), "{command:?}: undo");
            assert_eq!(history.layout(), &before, "{command:?}: undone");
            assert!(history.redo(), "{command:?}: redo");
            assert_eq!(history.layout(), &after, "{command:?}: redone");
        }
    }

    #[test]
    fn a_move_that_changes_nothing_is_no_undo_step() {
        let mut history = LayoutHistory::new(fixture());
        history.apply(reorder_cmd("c", 2)).unwrap();
        assert!(!history.can_undo(), "nothing to undo");
    }
}

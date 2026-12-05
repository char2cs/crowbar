use protocol::PaneId;

use crate::error::{Error, Result};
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
    let home = match home_of(layout, &instance, onto.0)? {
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
    match home_of(layout, &instance, onto)? {
        Home::Held(_) => Ok(()),
        Home::Tab(home) => tab_at(layout, home, onto)?.open_in_group_behind(instance, onto),
    }
}

enum Home {
    Held(PaneId),
    Tab(usize),
}

fn home_of(
    layout: &Layout,
    instance: &PaneInstance,
    onto: &PaneId,
) -> Result<Home> {
    if layout.pane(&instance.pane_id).is_some() {
        return Err(Error::DuplicatePane(instance.pane_id.clone()));
    }
    if instance.type_id.is_chat() {
        return Err(Error::ChatIsNotATab(instance.pane_id.clone()));
    }
    let home = layout.index_of_pane(onto)?;
    Ok(
        match layout.find_pane(&instance.type_id, &instance.params) {
            Some(open_already) => Home::Held(open_already.pane_id.clone()),
            None => Home::Tab(home),
        },
    )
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
    use crate::layout::tab::Tab;
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;
    use crate::layout::command::Command;
    use crate::layout::layout_history::LayoutHistory;
    use crate::tab_id::TabId;
    use crate::tree::edge::Edge;
    use crate::tree::geometry::rect::Rect;
    use crate::tree::placement::Placement;

    const SCREEN: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 3000.0,
        height: 1000.0,
    };

    fn id(name: &str) -> PaneId {
        PaneId::new(name).unwrap()
    }

    fn pane(name: &str) -> PaneInstance {
        PaneInstance {
            pane_id: id(name),
            type_id: PaneTypeId::new("core.terminal").unwrap(),
            params: Params::default().with("terminalId", name).unwrap(),
            state: PaneState::default(),
        }
    }

    fn apply(
        layout: &mut Layout,
        command: Command,
    ) {
        layout.apply(command).unwrap();
        layout.validate().unwrap();
    }

    fn open_cmd(
        instance: PaneInstance,
        seat: (&str, Option<usize>),
    ) -> Command {
        Command::OpenPaneInGroup {
            instance,
            onto: id(seat.0),
            index: seat.1,
        }
    }

    fn reorder_cmd(
        moved: &str,
        index: usize,
    ) -> Command {
        Command::ReorderPane {
            pane: id(moved),
            index,
        }
    }

    fn at(
        target: &str,
        edge: Edge,
    ) -> Placement {
        Placement {
            target: id(target),
            edge,
        }
    }

    fn open_in(
        layout: &mut Layout,
        new: &str,
        seat: (&str, Option<usize>),
    ) {
        apply(layout, open_cmd(pane(new), seat));
    }

    fn stack(
        layout: &mut Layout,
        new: &str,
        onto: &str,
    ) {
        open_in(layout, new, (onto, None));
    }

    fn split(
        layout: &mut Layout,
        tab: u64,
        new: &str,
    ) {
        let placement = layout
            .tab(TabId(tab))
            .and_then(Tab::focused)
            .map(|target| Placement {
                target: target.clone(),
                edge: Edge::Right,
            });
        let command = Command::OpenPane {
            tab: TabId(tab),
            instance: chat(new),
            placement,
        };
        apply(layout, command);
    }

    fn chat(name: &str) -> PaneInstance {
        PaneInstance {
            type_id: PaneTypeId::new(PaneTypeId::CHAT).unwrap(),
            params: Params::default().with("chatId", name).unwrap(),
            ..pane(name)
        }
    }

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

    fn add_tab(
        layout: &mut Layout,
        tab: u64,
    ) {
        let command = Command::AddTab {
            id: TabId(tab),
            title: format!("tab {tab}"),
            space: crate::SpaceId::default(),
        };
        apply(layout, command);
    }

    fn focus(
        layout: &mut Layout,
        name: &str,
    ) {
        apply(layout, Command::FocusPane { pane: id(name) });
    }

    fn close(
        layout: &mut Layout,
        name: &str,
    ) {
        apply(layout, Command::ClosePane { pane: id(name) });
    }

    fn refuses(
        command: Command,
        error: &Error,
        name: &str,
    ) {
        let mut layout = fixture();
        let before = layout.clone();
        assert_eq!(layout.apply(command).as_ref(), Err(error), "{name}");
        assert_eq!(layout, before, "{name}: unchanged");
    }

    type Seeded = (u64, &'static str, &'static [&'static str]);

    const GROUPS: [Seeded; 5] = [
        (1, "A", &["a", "b", "c"]),
        (1, "D", &["d"]),
        (1, "E", &["e", "f"]),
        (2, "X", &["x", "y"]),
        (3, "Z", &["z"]),
    ];

    fn fixture() -> Layout {
        let mut layout = Layout::default();
        for tab in 1..=3 {
            add_tab(&mut layout, tab);
        }
        for group in GROUPS {
            seed(&mut layout, group);
        }
        focus(&mut layout, "c");
        layout
            .apply(Command::ActivateTab { tab: TabId(1) })
            .unwrap();
        layout
    }

    fn seed(
        layout: &mut Layout,
        (tab, chat, tabs): Seeded,
    ) {
        split(layout, tab, chat);
        for new in tabs {
            stack(layout, new, chat);
        }
    }

    fn marked(
        name: &PaneId,
        active: &PaneId,
    ) -> String {
        if name == active {
            return format!("{name}*");
        }
        name.to_string()
    }

    fn written(
        names: &[PaneId],
        active: &PaneId,
    ) -> String {
        let marked: Vec<String> = names.iter().map(|name| marked(name, active)).collect();
        marked.join(" ")
    }

    fn strips(
        layout: &Layout,
        tab: u64,
    ) -> Vec<String> {
        let tab = layout.tab(TabId(tab)).unwrap();
        tab.leaves(SCREEN)
            .iter()
            .filter_map(|(_, group)| Some(written(group.tabs(), group.shown()?)))
            .collect()
    }

    fn focused(layout: &Layout) -> String {
        layout
            .showing("")
            .and_then(|tab| tab.focused().map(ToString::to_string))
            .unwrap_or_default()
    }

    fn shown_tab(layout: &Layout) -> Option<TabId> {
        layout.showing("").map(Tab::id)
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

    #[test]
    fn a_pane_opened_behind_joins_the_end_of_its_strip_and_moves_nothing_into_view() {
        let cases = [("a", 1, "a b c* n"), ("d", 1, "d* n"), ("z", 3, "z* n")];
        for (onto, tab, strip) in cases {
            let mut layout = fixture();
            let behind = Command::OpenPaneBehind {
                instance: pane("n"),
                onto: id(onto),
            };
            apply(&mut layout, behind);
            let all = strips(&layout, tab);
            let joined = all.iter().find(|written| written.contains('n'));
            assert_eq!(joined.map(String::as_str), Some(strip), "{onto}");
            assert_eq!(focused(&layout), "c", "{onto}: focus kept");
            assert_eq!(shown_tab(&layout), Some(TabId(1)), "{onto}: tab kept");
        }
    }

    #[test]
    fn a_pane_already_open_is_left_where_it_is_when_opened_behind() {
        let mut layout = fixture();
        let before = layout.clone();
        let again = Command::OpenPaneBehind {
            instance: PaneInstance {
                pane_id: id("again"),
                ..pane("x")
            },
            onto: id("a"),
        };
        apply(&mut layout, again);
        assert_eq!(layout, before);
    }

    struct Reopened {
        name: &'static str,
        existing: &'static str,
        onto: &'static str,
        tab: u64,
        strip: &'static str,
    }

    const REOPENED: &[Reopened] = &[
        Reopened {
            name: "in the same strip",
            existing: "a",
            onto: "b",
            tab: 1,
            strip: "a* b c",
        },
        Reopened {
            name: "in another group",
            existing: "d",
            onto: "a",
            tab: 1,
            strip: "d*",
        },
        Reopened {
            name: "in another tab",
            existing: "z",
            onto: "a",
            tab: 3,
            strip: "z*",
        },
    ];

    #[test]
    fn a_pane_that_is_open_somewhere_is_focused_where_it_is() {
        for case in REOPENED {
            let mut layout = fixture();
            let mut copy = pane(case.existing);
            copy.pane_id = id("copy");
            apply(&mut layout, open_cmd(copy, (case.onto, None)));
            assert_eq!(layout.pane_count(), 14, "{}: nothing new", case.name);
            assert!(layout.pane(&id("copy")).is_none(), "{}: dropped", case.name);
            let all = strips(&layout, case.tab);
            let strip = all.iter().find(|strip| strip.contains(case.existing));
            assert_eq!(strip.map(String::as_str), Some(case.strip), "{}", case.name);
            assert_eq!(shown_tab(&layout), Some(TabId(case.tab)), "{}", case.name);
            assert_eq!(focused(&layout), case.existing, "{}: focus", case.name);
        }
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

    struct Closing {
        name: &'static str,
        shown: &'static str,
        closed: &'static str,
        strip: &'static str,
        focus: &'static str,
    }

    const CLOSING: &[Closing] = &[
        Closing {
            name: "active first",
            shown: "a",
            closed: "a",
            strip: "b* c",
            focus: "b",
        },
        Closing {
            name: "active middle",
            shown: "b",
            closed: "b",
            strip: "a c*",
            focus: "c",
        },
        Closing {
            name: "active last",
            shown: "c",
            closed: "c",
            strip: "a b*",
            focus: "b",
        },
        Closing {
            name: "hidden member",
            shown: "c",
            closed: "a",
            strip: "b c*",
            focus: "c",
        },
        Closing {
            name: "hidden member while another is shown",
            shown: "a",
            closed: "c",
            strip: "a* b",
            focus: "a",
        },
        Closing {
            name: "the chat of a group",
            shown: "d",
            closed: "D",
            strip: "e f*",
            focus: "f",
        },
        Closing {
            name: "shown in an unfocused group",
            shown: "c",
            closed: "f",
            strip: "e*",
            focus: "c",
        },
        Closing {
            name: "hidden in an unfocused group",
            shown: "c",
            closed: "e",
            strip: "f*",
            focus: "c",
        },
    ];

    #[test]
    fn closing_a_member_shows_its_neighbour_and_hands_over_focus() {
        for case in CLOSING {
            let mut layout = fixture();
            focus(&mut layout, case.shown);
            close(&mut layout, case.closed);
            let all = strips(&layout, 1);
            let listed = all.join(" | ");
            assert!(
                all.iter().any(|group| group == case.strip),
                "{}: {listed}",
                case.name
            );
            assert_eq!(focused(&layout), case.focus, "{}: {listed}", case.name);
        }
    }

    #[test]
    fn closing_the_chat_of_a_group_gives_its_space_to_the_neighbour() {
        let mut layout = fixture();
        focus(&mut layout, "d");
        close(&mut layout, "D");
        assert_eq!(strips(&layout, 1), ["a b c*", "e f*"], "strips");
    }

    #[test]
    fn closing_the_last_pane_of_a_tab_closes_the_tab_and_shows_the_next() {
        let mut layout = fixture();
        focus(&mut layout, "z");
        close(&mut layout, "Z");
        assert!(layout.tab(TabId(3)).is_none(), "tab gone");
        assert_eq!(shown_tab(&layout), Some(TabId(2)), "next tab");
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

    #[test]
    fn a_chat_cannot_be_dropped_on_its_own_edge() {
        let command = Command::MovePane {
            pane: id("D"),
            placement: at("D", Edge::Left),
        };
        refuses(command, &Error::SamePane(id("D")), "own edge");
    }

    #[test]
    fn swapping_exchanges_places_across_groups_and_keeps_the_focused_pane_shown() {
        let mut layout = fixture();
        apply(
            &mut layout,
            Command::SwapPanes {
                a: id("c"),
                b: id("f"),
            },
        );
        assert_eq!(strips(&layout, 1), ["a b f*", "d*", "e c*"], "places");
        assert_eq!(focused(&layout), "c", "focus follows the pane");
    }

    #[test]
    fn swapping_across_groups_leaves_the_same_panes_pinned() {
        let mut layout = fixture();
        apply(&mut layout, Command::PinPane { pane: id("a") });
        let swap = Command::SwapPanes {
            a: id("a"),
            b: id("f"),
        };
        apply(&mut layout, swap);
        let tab = layout.tab(TabId(1)).unwrap();
        let pinned = |name: &str| {
            let pane = id(name);
            tab.group_of(&pane)
                .is_some_and(|group| group.is_pinned(&pane))
        };
        let seen: Vec<bool> = ["a", "b", "c", "e", "f"].map(pinned).into();
        assert_eq!(seen, [true, false, false, false, false], "only a is pinned");
    }

    #[test]
    fn swapping_inside_a_strip_reorders_it() {
        let mut layout = fixture();
        apply(
            &mut layout,
            Command::SwapPanes {
                a: id("a"),
                b: id("c"),
            },
        );
        assert_eq!(strips(&layout, 1), ["c* b a", "d*", "e f*"], "strip");
        assert_eq!(focused(&layout), "c", "focus");
    }

    #[test]
    fn an_editor_tab_cannot_be_detached_without_its_chat() {
        let mut layout = fixture();
        let before = layout.clone();
        let command = Command::DetachPane {
            pane: id("b"),
            new_tab: TabId(9),
            title: "b".into(),
        };
        assert_eq!(layout.apply(command), Err(Error::NotAChat(id("b"))));
        assert_eq!(layout, before, "unchanged");
    }

    #[test]
    fn a_tab_moved_to_another_tab_joins_the_focused_group_there() {
        let mut layout = fixture();
        let command = Command::MovePaneToTab {
            pane: id("b"),
            to: TabId(3),
            placement: None,
        };
        apply(&mut layout, command);
        assert_eq!(strips(&layout, 1), ["a c*", "d*", "e f*"], "source");
        assert_eq!(strips(&layout, 3), ["z b*"], "destination");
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

    #[test]
    fn stacked_layouts_survive_the_stored_form() {
        let layout = fixture();
        let bytes = crate::layout::stored::model::store(&layout, &[]).unwrap();
        assert_eq!(
            crate::layout::stored::model::load(&bytes).unwrap().layout(),
            &layout,
            "round trip"
        );
    }

    fn stored_group(
        panes: &serde_json::Value,
        active: &str,
        focused: &str,
    ) -> String {
        let terminal = |name: &str| serde_json::json!({"paneId": name, "type": "core.terminal", "params": {"id": name}, "state": null});
        let chat =
            serde_json::json!({"paneId": "c", "type": "core.chat", "params": {}, "state": null});
        let tree = serde_json::json!({"node": "leaf", "chat": "c", "tabs": panes, "active": active,
            "pinned": 0, "editorOpen": true, "chatSelected": false});
        let tab = serde_json::json!({"id": 1, "title": "t", "space": "", "tree": tree,
            "focused": focused, "panes": {"a": terminal("a"), "b": terminal("b"), "c": chat}});
        serde_json::json!({"version": crate::SCHEMA_VERSION, "shown": {"": 1}, "tabs": [tab]})
            .to_string()
    }

    #[test]
    fn a_stored_group_that_breaks_an_invariant_is_refused() {
        let two = serde_json::json!(["a", "b"]);
        let cases = [
            ("fine", stored_group(&two, "a", "a"), true),
            (
                "empty group",
                stored_group(&serde_json::json!([]), "a", "a"),
                false,
            ),
            ("shows a stranger", stored_group(&two, "zz", "a"), false),
            (
                "repeats a pane",
                stored_group(&serde_json::json!(["a", "a", "b"]), "a", "a"),
                false,
            ),
            (
                "misses a pane",
                stored_group(&serde_json::json!(["a"]), "a", "a"),
                false,
            ),
            (
                "focus on a hidden member",
                stored_group(&two, "a", "b"),
                false,
            ),
        ];
        for (name, document, loads) in cases {
            let loaded = crate::layout::stored::model::load(document.as_bytes());
            assert_eq!(loaded.is_ok(), loads, "{name}: {loaded:?}");
        }
    }
}

use layout::{Command, EditorView, Layout, PaneGroup, PaneStanding, Rect, Tab};
use protocol::PaneId;

const ANY_BOUNDS: Rect = Rect {
    x: 0.0,
    y: 0.0,
    width: 1000.0,
    height: 1000.0,
};

pub(crate) fn focused_group(tab: &Tab) -> Option<&PaneGroup> {
    tab.group_of(tab.focused()?)
}

pub(crate) fn ide_focused(
    layout: &Layout,
    space: &str,
) -> bool {
    let Some(tab) = layout.showing(space) else {
        return false;
    };
    let focused = tab.focused().and_then(|pane| tab.pane(pane));
    let in_a_tab = focused.is_some_and(|pane| PaneStanding::of(&pane.type_id) == PaneStanding::Ide);
    in_a_tab || focused_group(tab).is_some_and(PaneGroup::shows_ide_menu)
}

pub(crate) fn close_command(
    tab: &Tab,
    on_screen: impl FnOnce(&PaneId) -> bool,
) -> Option<Command> {
    let group = focused_group(tab)?;
    let ide = tab.focused().is_some_and(on_screen);
    if ide && group.shows_ide_menu() {
        let pane = group.chat()?.clone();
        let view = EditorView::Closed;
        return Some(Command::SetEditorView { pane, view });
    }
    if tab.is_pinned() {
        return None;
    }
    let editor = group.active_tab().filter(|_| ide);
    let split_top = group.top().filter(|_| listed(tab).len() > 1);
    let pane = editor.or(split_top)?.clone();
    Some(Command::ClosePane { pane })
}

pub(crate) fn editor_toggle(
    tab: &Tab,
    on_screen: impl FnOnce(&PaneId) -> bool,
) -> Option<Command> {
    let group = focused_group(tab)?;
    let chat = group.chat()?;
    let pane = tab.focused()?;
    if on_screen(pane) {
        let view = EditorView::of(group).flipped();
        let pane = pane.clone();
        return Some(Command::SetEditorView { pane, view });
    }
    let reveal = group.active_tab().map_or_else(
        || Command::ShowIdeMenu { pane: chat.clone() },
        |pane| Command::FocusPane { pane: pane.clone() },
    );
    Some(reveal)
}

pub(crate) fn listed(tab: &Tab) -> Vec<PaneId> {
    placed(tab).into_iter().map(|(_, top)| top).collect()
}

pub(crate) fn placed(tab: &Tab) -> Vec<(Rect, PaneId)> {
    tab.leaves(ANY_BOUNDS)
        .into_iter()
        .filter_map(|(at, group)| Some((at, group.top()?.clone())))
        .collect()
}

#[cfg(test)]
mod tests {
    use layout::{PaneInstance, TabId};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;

    fn instance(
        name: &str,
        kind: &str,
    ) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(name).unwrap(),
            type_id: PaneTypeId::new(kind).unwrap(),
            params: Params::default().with("id", name).unwrap(),
            state: PaneState::default(),
        }
    }

    type Opened = &'static [(&'static str, &'static str)];

    fn layout_of(panes: &[(&str, &str)]) -> Layout {
        let mut layout = Layout::default();
        layout
            .apply(Command::AddTab {
                id: TabId(1),
                title: String::new(),
                space: layout::SpaceId::default(),
            })
            .unwrap();
        for (name, kind) in panes {
            layout.apply(open(name, kind)).unwrap();
        }
        layout
    }

    fn open(
        name: &str,
        kind: &str,
    ) -> Command {
        Command::OpenPane {
            tab: TabId(1),
            instance: instance(name, kind),
            placement: None,
        }
    }

    struct Listing {
        name: &'static str,
        opened: Opened,
        listed: &'static [&'static str],
    }

    const LISTINGS: &[Listing] = &[
        Listing {
            name: "chats are the view tabs, editor tabs are not",
            opened: &[
                ("a", "core.chat"),
                ("b", "core.chat"),
                ("t1", "core.terminal"),
                ("t2", "core.terminal"),
            ],
            listed: &["a", "b"],
        },
        Listing {
            name: "a Settings pane is listed like a chat",
            opened: &[("s", "core.settings"), ("c1", "core.chat")],
            listed: &["s", "c1"],
        },
    ];

    #[test]
    fn the_top_bar_lists_the_pane_each_group_stands_on() {
        for case in LISTINGS {
            let layout = layout_of(case.opened);
            let tab = layout.showing("").unwrap();
            let names: Vec<String> = listed(tab).iter().map(ToString::to_string).collect();
            assert_eq!(names, case.listed, "{}", case.name);
        }
    }

    fn showing_the_menu(
        mut layout: Layout,
        pane: &str,
    ) -> Layout {
        let pane = PaneId::new(pane).unwrap();
        layout.apply(Command::ShowIdeMenu { pane }).unwrap();
        layout
    }

    type IdeCase = (Opened, Option<&'static str>, bool);

    #[test]
    fn the_ide_holds_focus_when_an_editor_tab_is_focused_or_the_menu_shows() {
        const CASES: &[IdeCase] = &[
            (&[], None, false),
            (&[("c1", "core.chat")], None, false),
            (&[("s", "core.settings")], None, false),
            (&[("c1", "core.chat")], Some("c1"), true),
            (&[("c1", "core.chat"), ("e1", "core.editor")], None, true),
            (&[("c1", "core.chat"), ("t1", "core.terminal")], None, true),
        ];
        assert!(!ide_focused(&Layout::default(), ""), "no view");
        for (opened, menu, expected) in CASES {
            let layout = layout_of(opened);
            let layout = match menu {
                Some(pane) => showing_the_menu(layout, pane),
                None => layout,
            };
            assert_eq!(ide_focused(&layout, ""), *expected, "{opened:?} {menu:?}");
        }
    }

    #[test]
    fn closing_on_the_menu_closes_the_ide_and_never_the_chat() {
        let two_chats = layout_of(&[("c1", "core.chat"), ("c2", "core.chat")]);
        let layout = showing_the_menu(two_chats, "c2");
        let closing = close_command(layout.showing("").unwrap(), |_| true);
        let pane = PaneId::new("c2").unwrap();
        let view = EditorView::Closed;
        assert_eq!(closing, Some(Command::SetEditorView { pane, view }));
    }

    fn closes(name: &str) -> Command {
        let pane = PaneId::new(name).unwrap();
        Command::ClosePane { pane }
    }

    type Closing = (Opened, bool, Option<&'static str>);

    const WITH_A_SPLIT: Opened = &[
        ("c1", "core.chat"),
        ("c2", "core.chat"),
        ("e1", "core.editor"),
    ];

    #[test]
    fn close_takes_the_editor_tab_on_screen_then_a_split_chat_and_never_a_lone_chat() {
        const CASES: &[Closing] = &[
            (&[("c1", "core.chat")], true, None),
            (
                &[("c1", "core.chat"), ("c2", "core.chat")],
                true,
                Some("c2"),
            ),
            (&[("s", "core.settings")], true, Some("s")),
            (
                &[("c1", "core.chat"), ("e1", "core.editor")],
                true,
                Some("e1"),
            ),
            (
                &[
                    ("c1", "core.chat"),
                    ("e1", "core.editor"),
                    ("e2", "core.editor"),
                ],
                true,
                Some("e2"),
            ),
            (&[("c1", "core.chat"), ("e1", "core.editor")], false, None),
            (WITH_A_SPLIT, false, Some("c2")),
        ];
        for (opened, on_screen, expected) in CASES {
            let layout = layout_of(opened);
            let closing = close_command(layout.showing("").unwrap(), |_| *on_screen);
            assert_eq!(closing, expected.map(closes), "{opened:?} {on_screen}");
        }
    }

    const PINNED: [Opened; 5] = [
        &[("s", "core.settings")],
        &[("c1", "core.chat"), ("s", "core.settings")],
        &[("c1", "core.chat"), ("c2", "core.chat")],
        &[("c1", "core.chat"), ("e1", "core.editor")],
        &[("c1", "core.chat"), ("t1", "core.terminal")],
    ];

    type OnScreen = fn(&PaneId) -> bool;

    const SEEN: [OnScreen; 2] = [|_| true, |_| false];

    fn closing_in_pinned(
        opened: Opened,
        on_screen: OnScreen,
    ) -> Option<Command> {
        let mut layout = layout_of(opened);
        let tab = TabId(1);
        layout.apply(Command::PinTab { tab }).unwrap();
        close_command(layout.showing("").unwrap(), on_screen)
    }

    #[test]
    fn close_takes_nothing_out_of_a_pinned_tab() {
        for opened in PINNED {
            let closing = SEEN.map(|on_screen| closing_in_pinned(opened, on_screen));
            assert_eq!(closing, [None, None], "{opened:?}");
        }
    }

    type Toggle = (Opened, bool, Option<fn() -> Command>);

    fn closes_the_ide() -> Command {
        let pane = PaneId::new("e1").unwrap();
        let view = EditorView::Closed;
        Command::SetEditorView { pane, view }
    }

    fn focuses_the_tab() -> Command {
        let pane = PaneId::new("e1").unwrap();
        Command::FocusPane { pane }
    }

    fn shows_the_menu() -> Command {
        let pane = PaneId::new("c1").unwrap();
        Command::ShowIdeMenu { pane }
    }

    const WITH_A_TAB: Opened = &[("c1", "core.chat"), ("e1", "core.editor")];

    #[test]
    fn the_toggle_closes_an_ide_on_screen_and_otherwise_brings_it_up() {
        const CASES: &[Toggle] = &[
            (&[], false, None),
            (&[("s", "core.settings")], true, None),
            (&[("c1", "core.chat")], false, Some(shows_the_menu)),
            (WITH_A_TAB, true, Some(closes_the_ide)),
            (WITH_A_TAB, false, Some(focuses_the_tab)),
        ];
        for (opened, on_screen, expected) in CASES {
            let layout = layout_of(opened);
            let toggle = layout
                .showing("")
                .and_then(|tab| editor_toggle(tab, |_| *on_screen));
            let expected = expected.map(|command| command());
            assert_eq!(toggle, expected, "{opened:?} {on_screen}");
        }
    }
}

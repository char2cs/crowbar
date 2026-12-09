use gpui::Context;
use layout::{PaneGroup, Tab};
use protocol::PaneId;
use settings::{Key, Read as _};
use sidebar::{Activity, Mark, Row, Titling};
use viewtabs::{MemberFocus, MemberKind, MemberView, TabView};

use crate::panes::ide::tab_scope::TabScope;
use crate::panes::kinds::chat_label::LOADING_CHAT;
use crate::panes::tracking::group_focus;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::assembly::tab_inputs::TabInputs;

pub(crate) const TAB_LIST_SCOPE: &str = "tabListScope";
const SETTINGS_LABEL: &str = "Settings";
const THREAD_ID: &str = "threadId";

impl ShellView {
    pub(crate) fn push_tabs(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let scope = self.tab_scope();
        let space = self.state.space();
        let inputs = TabInputs {
            layout: self.state.layout_revision(),
            chats: self.data.revision(),
            space: space.clone(),
            scope,
        };
        if self.tab_inputs.as_ref() == Some(&inputs) {
            return;
        }
        let layout = self.state.layout();
        let chats = |chat: &str| (self.data.chat_row(chat), self.data.chat_mark(chat));
        let tabs: Vec<TabView> = layout
            .tabs()
            .iter()
            .filter(|tab| scope.lists(&space, tab.space()) && !layout.is_floating(tab.id()))
            .map(|tab| TabView {
                id: tab.id(),
                pinned: tab.is_pinned(),
                members: members(layout, &chats, tab),
            })
            .collect();
        let active = layout.showing(&space).map(Tab::id);
        self.tabs
            .update(cx, |bar, cx| bar.set_tabs(tabs, active, cx));
        self.tab_inputs = Some(inputs);
    }

    pub(crate) fn tab_scope(&mut self) -> TabScope {
        let stored = self
            .settings_backend()
            .and_then(|backend| backend.get(&Key::new(TAB_LIST_SCOPE)));
        TabScope::from_setting(stored.as_ref().and_then(settings::Value::as_text))
    }
}

type ChatFacts = (Option<Row>, Option<Mark>);
type ChatReads<'a> = &'a dyn Fn(&str) -> ChatFacts;

fn members(
    layout: &layout::Layout,
    chats: ChatReads<'_>,
    tab: &Tab,
) -> Vec<MemberView> {
    let held = group_focus::focused_group(tab).and_then(PaneGroup::top);
    group_focus::listed(tab)
        .iter()
        .map(|pane| MemberView {
            focus: focus_of(pane, held),
            ..member(layout, chats, pane)
        })
        .collect()
}

fn focus_of(
    pane: &PaneId,
    held: Option<&PaneId>,
) -> MemberFocus {
    held.filter(|held| *held != pane)
        .map_or(MemberFocus::Focused, |_| MemberFocus::Dimmed)
}

fn member(
    layout: &layout::Layout,
    chats: ChatReads<'_>,
    pane: &PaneId,
) -> MemberView {
    let instance = layout.pane(pane);
    if instance.is_some_and(|found| found.type_id.is_settings()) {
        return settings_member(pane);
    }
    let thread = instance.and_then(|found| found.params.get(THREAD_ID));
    chat_member(pane, thread.map_or_default(chats))
}

fn settings_member(pane: &PaneId) -> MemberView {
    MemberView {
        pane: pane.clone(),
        label: SETTINGS_LABEL.into(),
        provisional: false,
        working: false,
        kind: MemberKind::Settings,
        mark: None,
        focus: MemberFocus::Focused,
    }
}

fn is_working(row: &Row) -> bool {
    row.activity == Activity::Working
}

fn chat_member(
    pane: &PaneId,
    (row, mark): ChatFacts,
) -> MemberView {
    let working = row.as_ref().is_some_and(is_working);
    let (label, provisional) = row.map_or((LOADING_CHAT.into(), true), |row| {
        (row.label, row.titling == Titling::Provisional)
    });
    MemberView {
        pane: pane.clone(),
        label: label.into(),
        provisional,
        working,
        kind: MemberKind::Chat,
        mark,
        focus: MemberFocus::Focused,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{MouseButton, TestAppContext};

    use super::*;
    use crate::panes::kinds::core_panes::CHAT;
    use crate::shell::shell_view::tests::open_started_shell;

    fn layout_holding(
        pane: &PaneId,
        type_id: &str,
        params: protocol::Params,
    ) -> layout::Layout {
        let mut layout = layout::Layout::default();
        let tab = layout::TabId(1);
        layout
            .apply(layout::Command::AddTab {
                id: tab,
                title: "t".into(),
                space: layout::SpaceId::default(),
            })
            .unwrap();
        let instance = layout::PaneInstance {
            pane_id: pane.clone(),
            type_id: protocol::PaneTypeId::new(type_id).unwrap(),
            params,
            state: protocol::PaneState::default(),
        };
        layout
            .apply(layout::Command::OpenPane {
                tab,
                instance,
                placement: None,
            })
            .unwrap();
        layout
    }

    fn thread(chat: &str) -> protocol::Params {
        protocol::Params::default().with(THREAD_ID, chat).unwrap()
    }

    fn row(
        label: &str,
        titling: Titling,
        activity: Activity,
    ) -> Row {
        let mut row = Row::new("c1", sidebar::RowKind::Chat, 0, label);
        row.titling = titling;
        row.activity = activity;
        row
    }

    #[test]
    fn only_the_members_beside_the_focused_group_are_dimmed() {
        let (held, other) = (PaneId::new("p1").unwrap(), PaneId::new("p2").unwrap());
        let cases = [
            (&held, Some(&held), MemberFocus::Focused),
            (&other, Some(&held), MemberFocus::Dimmed),
            (&other, None, MemberFocus::Focused),
        ];
        for (pane, focused, expected) in cases {
            assert_eq!(focus_of(pane, focused), expected, "{pane:?} of {focused:?}");
        }
    }

    #[test]
    fn a_chat_member_reads_its_title_from_the_chat() {
        type Case = (Option<(&'static str, Titling)>, (&'static str, bool));
        const CASES: [Case; 3] = [
            (
                Some(("Perf fixture", Titling::Final)),
                ("Perf fixture", false),
            ),
            (
                Some(("Untitled chat", Titling::Provisional)),
                ("Untitled chat", true),
            ),
            (None, (LOADING_CHAT, true)),
        ];
        let pane = PaneId::new("p7").unwrap();
        let layout = layout_holding(&pane, CHAT, thread("c1"));
        for (known, (label, provisional)) in CASES {
            let found = known.map(|(text, titling)| row(text, titling, Activity::Idle));
            let rows = |_: &str| (found.clone(), None);
            let member = member(&layout, &rows, &pane);
            assert_eq!(
                (member.label.as_ref(), member.provisional, member.kind),
                (label, provisional, MemberKind::Chat),
                "{known:?}"
            );
        }
    }

    #[test]
    fn a_chat_member_wears_its_chats_logo() {
        let pane = PaneId::new("p7").unwrap();
        let layout = layout_holding(&pane, CHAT, thread("c1"));
        let logo = || Some(Mark::Emoji("x".into()));
        let chats = |chat: &str| (None, (chat == "c1").then(logo).flatten());
        assert_eq!(member(&layout, &chats, &pane).mark, logo());
    }

    #[test]
    fn a_chat_member_spins_while_its_chat_works() {
        let pane = PaneId::new("p7").unwrap();
        let layout = layout_holding(&pane, CHAT, thread("c1"));
        let busy = |_: &str| (Some(row("Review", Titling::Final, Activity::Working)), None);
        assert!(member(&layout, &busy, &pane).working, "working");
        let idle = |_: &str| (Some(row("Review", Titling::Final, Activity::Idle)), None);
        assert!(!member(&layout, &idle, &pane).working, "idle");
    }

    #[test]
    fn a_settings_member_reads_settings() {
        let pane = PaneId::new("p7").unwrap();
        let params = protocol::Params::default();
        let layout = layout_holding(&pane, protocol::PaneTypeId::SETTINGS, params);
        let none = |_: &str| (None, None);
        let member = member(&layout, &none, &pane);
        assert_eq!(
            (member.label.as_ref(), member.kind, member.provisional),
            ("Settings", MemberKind::Settings, false)
        );
    }

    fn listed(opened: &mut crate::shell::shell_view::tests::Opened) -> Vec<layout::TabId> {
        opened.shell.read_with(&opened.window, |shell, cx| {
            shell.tabs.read(cx).listed().collect()
        })
    }

    #[gpui::test]
    fn tabs_are_rebuilt_only_when_the_layout_changed(cx: &mut TestAppContext) {
        let mut opened = crate::shell::shell_view::tests::open_shell(cx);
        let planted = TabView {
            id: layout::TabId(900),
            pinned: false,
            members: Vec::new(),
        };
        opened.shell.update(&mut opened.window, |shell, cx| {
            let bar = shell.tabs.clone();
            bar.update(cx, |bar, cx| bar.set_tabs(vec![planted], None, cx));
            shell.push_tabs(cx);
        });
        assert_eq!(
            listed(&mut opened),
            [layout::TabId(900)],
            "nothing changed, so nothing was rebuilt"
        );
        let space = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.space());
        let tab = layout::Command::AddTab {
            id: layout::TabId(901),
            title: "t".into(),
            space: layout::SpaceId::new(space),
        };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.state.apply(vec![tab]);
            shell.push_tabs(cx);
        });
        let shown = listed(&mut opened);
        assert!(shown.contains(&layout::TabId(901)), "{shown:?}");
        assert!(!shown.contains(&layout::TabId(900)), "{shown:?}");
    }

    #[gpui::test]
    fn the_pane_under_a_flush_first_tab_is_told_to_square_that_corner(cx: &mut TestAppContext) {
        let mut opened = crate::shell::shell_view::tests::open_shell(cx);
        opened.window.update(|window, _| window.refresh());
        opened.window.run_until_parked();
        let shell = opened.shell.read_with(&opened.window, |shell, cx| {
            layoutview::PaneChrome::joined_corners(&*shell.source, cx)
        });
        assert_eq!(shell, (1.0, 0.0));
    }

    #[gpui::test]
    fn dragging_a_tab_along_the_strip_never_touches_the_web_views(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let window = &mut opened.window;
        let slot = window.debug_bounds("tab-slot-0").expect("slot").center();
        let (none, left) = (gpui::Modifiers::none(), MouseButton::Left);
        let off = |x: f32, y: f32| slot + gpui::point(gpui::px(x), gpui::px(y));
        window.simulate_mouse_down(slot, left, none);
        window.run_until_parked();
        let before = opened.mock.calls().len();
        for (x, y) in [(10.0, 0.0), (30.0, 4.0), (60.0, 12.0), (90.0, -8.0)] {
            window.simulate_mouse_move(off(x, y), left, none);
            window.run_until_parked();
        }
        assert!(window.debug_bounds("tab-ghost").is_some(), "held");
        let during = opened.mock.calls().split_off(before);
        assert!(during.is_empty(), "{during:?}");
    }

    #[gpui::test]
    fn carrying_a_tab_about_leaves_the_web_views_alone(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let window = &mut opened.window;
        let slot = window.debug_bounds("tab-slot-0").expect("slot").center();
        let (none, left) = (gpui::Modifiers::none(), MouseButton::Left);
        let to = |x: f32| gpui::point(gpui::px(x), gpui::px(300.0));
        window.simulate_mouse_down(slot, left, none);
        window.simulate_mouse_move(slot + gpui::point(gpui::px(8.0), gpui::px(0.0)), left, none);
        window.simulate_mouse_move(to(500.0), left, none);
        let covered = opened.mock.calls().len();
        for x in [520.0, 540.0, 560.0] {
            window.simulate_mouse_move(to(x), left, none);
        }
        let during = opened.mock.calls().split_off(covered);
        assert!(during.is_empty(), "{during:?}");
    }
}

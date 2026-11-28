use gpui::Context;
use layout::{PaneGroup, Tab};
use protocol::PaneId;
use settings::{Key, Read as _};
use sidebar::{Activity, Row, Titling};
use viewtabs::{MemberFocus, MemberGlyph, MemberKind, MemberView, TabView};

use crate::panes::ide::tab_scope::TabScope;
use crate::panes::kinds::chat_label::unloaded_label;
use crate::panes::tracking::group_focus;
use crate::shell::shell_view::ShellView;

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
        let layout = self.state.layout();
        let rows = |chat: &str| self.data.chat_row(chat);
        let tabs: Vec<TabView> = layout
            .tabs()
            .iter()
            .filter(|tab| scope.lists(&space, tab.space()))
            .map(|tab| TabView {
                id: tab.id(),
                members: members(layout, &rows, tab),
            })
            .collect();
        let active = layout.showing(&space).map(Tab::id);
        self.tabs
            .update(cx, |bar, cx| bar.set_tabs(tabs, active, cx));
    }

    fn tab_scope(&mut self) -> TabScope {
        let stored = self
            .settings_backend()
            .and_then(|backend| backend.get(&Key::new(TAB_LIST_SCOPE)));
        TabScope::from_setting(stored.as_ref().and_then(settings::Value::as_text))
    }
}

type ChatRows<'a> = &'a dyn Fn(&str) -> Option<Row>;

fn members(
    layout: &layout::Layout,
    chat_rows: ChatRows<'_>,
    tab: &Tab,
) -> Vec<MemberView> {
    let held = group_focus::focused_group(tab).and_then(PaneGroup::top);
    group_focus::listed(tab)
        .iter()
        .map(|pane| MemberView {
            focus: focus_of(pane, held),
            ..member(layout, chat_rows, pane)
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
    chat_rows: ChatRows<'_>,
    pane: &PaneId,
) -> MemberView {
    let instance = layout.pane(pane);
    if instance.is_some_and(|found| found.type_id.is_settings()) {
        return settings_member(pane);
    }
    let thread = instance.and_then(|found| found.params.get(THREAD_ID));
    chat_member(pane, (thread, thread.and_then(chat_rows)))
}

fn settings_member(pane: &PaneId) -> MemberView {
    MemberView {
        pane: pane.clone(),
        label: SETTINGS_LABEL.into(),
        provisional: false,
        working: false,
        kind: MemberKind::Settings,
        glyph: None,
        focus: MemberFocus::Focused,
    }
}

fn is_working(row: &Row) -> bool {
    row.activity == Activity::Working
}

fn chat_member(
    pane: &PaneId,
    (thread, row): (Option<&str>, Option<Row>),
) -> MemberView {
    let working = row.as_ref().is_some_and(is_working);
    let glyph = row.as_ref().map(sidebar_glyph);
    let unloaded = unloaded_label(thread);
    let (label, provisional) = row.map_or((unloaded.into(), true), |row| {
        (row.label, row.titling == Titling::Provisional)
    });
    MemberView {
        pane: pane.clone(),
        label: label.into(),
        provisional,
        working,
        kind: MemberKind::Chat,
        glyph,
        focus: MemberFocus::Focused,
    }
}

fn sidebar_glyph(row: &Row) -> MemberGlyph {
    let glyph = sidebarview::ChatGlyph::of(row);
    MemberGlyph {
        icon: glyph.icon,
        weight: glyph.weight,
        color: glyph.tone.color(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::kinds::chat_label::{LOADING_CHAT, NEW_THREAD};
    use crate::panes::kinds::core_panes::CHAT;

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
            let rows = |_: &str| known.map(|(text, titling)| row(text, titling, Activity::Idle));
            let member = member(&layout, &rows, &pane);
            assert_eq!(
                (member.label.as_ref(), member.provisional, member.kind),
                (label, provisional, MemberKind::Chat),
                "{known:?}"
            );
        }
    }

    #[test]
    fn a_chat_member_leads_with_its_sidebar_glyph() {
        let pane = PaneId::new("p7").unwrap();
        let layout = layout_holding(&pane, CHAT, thread("c1"));
        let locked = |_: &str| {
            let mut held = row("main", Titling::Final, Activity::Idle);
            held.lock = sidebar::Lock::Locked;
            Some(held)
        };
        let glyph = member(&layout, &locked, &pane).glyph;
        assert_eq!(
            glyph.map(|glyph| glyph.icon),
            Some(ui::IconName::Lock),
            "a locked workspace's chat shows the lock, as develop's view tab does"
        );
    }

    #[test]
    fn a_chat_member_spins_while_its_chat_works() {
        let pane = PaneId::new("p7").unwrap();
        let layout = layout_holding(&pane, CHAT, thread("c1"));
        let busy = |_: &str| Some(row("Review", Titling::Final, Activity::Working));
        assert!(member(&layout, &busy, &pane).working, "working");
        let idle = |_: &str| Some(row("Review", Titling::Final, Activity::Idle));
        assert!(!member(&layout, &idle, &pane).working, "idle");
    }

    #[test]
    fn a_settings_member_reads_settings() {
        let pane = PaneId::new("p7").unwrap();
        let params = protocol::Params::default();
        let layout = layout_holding(&pane, protocol::PaneTypeId::SETTINGS, params);
        let none = |_: &str| None;
        let member = member(&layout, &none, &pane);
        assert_eq!(
            (member.label.as_ref(), member.kind, member.provisional),
            ("Settings", MemberKind::Settings, false)
        );
    }

    #[test]
    fn a_draft_reads_new_thread_provisionally() {
        let pane = PaneId::new("p7").unwrap();
        let params = thread("draft-u1").with("projectId", "p2").unwrap();
        let layout = layout_holding(&pane, CHAT, params);
        let none = |_: &str| None;
        let member = member(&layout, &none, &pane);
        assert_eq!(
            (member.label.as_ref(), member.provisional),
            (NEW_THREAD, true)
        );
    }
}

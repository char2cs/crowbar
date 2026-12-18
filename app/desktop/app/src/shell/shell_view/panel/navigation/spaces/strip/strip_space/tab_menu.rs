use std::rc::Rc;

use gpui::{Context, Pixels, Point, Window};
use keymap::ShellCommand;
use layout::{Command, Tab, TabId};
use ui::{MenuAction, MenuEdge, MenuItem, NativeMenu};

use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn open_tab_menu(
        &mut self,
        (tab, at): (TabId, Point<Pixels>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(held) = self.state.layout().tab(tab) else {
            return;
        };
        let (label, pinning) = pin_entry(held);
        let others = self.closable_beside(tab, cx);
        let close_others = entry("Close Others", cx, move |this, _, cx| {
            this.close_others(tab, cx);
        });
        let reopen = entry("Reopen Closed Tab", cx, |this, window, cx| {
            this.run_shell_command(ShellCommand::ReopenClosedTab, window, cx);
        });
        let items: Rc<[MenuItem]> = [
            entry(label, cx, move |this, _, cx| {
                this.apply_from_strip(std::slice::from_ref(&pinning), cx);
            }),
            entry("Close", cx, move |this, _, cx| {
                this.apply_from_strip(&[Command::CloseTab { tab }], cx);
            }),
            enabled_by(close_others, others.first().map(drop)),
            enabled_by(reopen, self.state.reopenable().then_some(())),
        ]
        .map(MenuItem::Action)
        .into();
        NativeMenu::open(&items, (at, MenuEdge::Start), (window, cx));
    }

    fn closable_beside(
        &self,
        kept: TabId,
        cx: &Context<'_, Self>,
    ) -> Vec<TabId> {
        let layout = self.state.layout();
        let unpinned = |id: &TabId| layout.tab(*id).is_some_and(|tab| !tab.is_pinned());
        let listed = self.tabs.read(cx).listed();
        listed.filter(|id| *id != kept).filter(unpinned).collect()
    }

    fn close_others(
        &mut self,
        kept: TabId,
        cx: &mut Context<'_, Self>,
    ) {
        let others = self.closable_beside(kept, cx);
        let shown = self.state.showing().map(Tab::id);
        let follow = shown.filter(|shown| others.contains(shown));
        let mut commands: Vec<Command> = others
            .into_iter()
            .map(|tab| Command::CloseTab { tab })
            .collect();
        commands.extend(follow.map(|_| Command::ActivateTab { tab: kept }));
        self.apply_from_strip(&commands, cx);
    }
}

fn pin_entry(tab: &Tab) -> (&'static str, Command) {
    let id = tab.id();
    if tab.is_pinned() {
        return ("Unpin Tab", Command::UnpinTab { tab: id });
    }
    ("Pin Tab", Command::PinTab { tab: id })
}

fn entry(
    label: &'static str,
    cx: &Context<'_, ShellView>,
    run: impl Fn(&mut ShellView, &mut Window, &mut Context<'_, ShellView>) + 'static,
) -> MenuAction {
    let shell = cx.entity();
    MenuAction::new(label, move |window, cx| {
        shell.update(cx, |this, cx| run(this, window, cx));
    })
}

fn enabled_by(
    action: MenuAction,
    found: Option<()>,
) -> MenuAction {
    match found {
        Some(()) => action,
        None => action.disabled(),
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Modifiers, MouseButton, TestAppContext};
    use keymap::ShellCommand;
    use layout::{Command, Tab};
    use protocol::PaneId;
    use ui::NativeEntry;
    use ui::testing::{Popped, answer_menus, entry_labelled};

    use crate::panes::surface::content::setting::settings_lookup::SETTINGS;
    use crate::panes::surface::kinds::core::core_panes::{CHAT, THREAD_ID, chat_params, chat_type};
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::{
        OTHER, keys_of, list_tabs, listed, panes_of, switch_to,
    };
    use crate::shell::shell_view::test_support::{Opened, open_started_shell};
    use crate::system::test_support::open_chat_beside;

    const SLOTS: [&str; 3] = ["tab-slot-0", "tab-slot-1", "tab-slot-2"];

    type Wanted = Rc<Cell<Option<&'static str>>>;

    struct Menus {
        popped: Popped,
        wanted: Wanted,
    }

    fn menus(cx: &mut TestAppContext) -> Menus {
        let wanted = Wanted::default();
        let read = Rc::clone(&wanted);
        let popped = answer_menus(cx, move |entries| {
            read.take().and_then(|label| entry_labelled(entries, label))
        });
        Menus { popped, wanted }
    }

    fn open_chats(
        opened: &mut Opened,
        chats: &[&str],
    ) {
        for chat in chats {
            open_one(opened, chat);
        }
        opened.window.run_until_parked();
    }

    fn open_one(
        opened: &mut Opened,
        chat: &str,
    ) {
        let view = (chat_type().unwrap(), chat_params(chat).unwrap());
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.open_from_sidebar(view, cx);
        });
    }

    fn chats_of(tab: &Tab) -> String {
        let panes = tab.pane_ids().into_iter();
        let chats = panes.filter_map(|pane| tab.pane(&pane)?.params.get(THREAD_ID));
        chats.collect::<Vec<_>>().join("+")
    }

    fn order(opened: &Opened) -> Vec<String> {
        opened.shell.read_with(&opened.window, |shell, _| {
            let tabs = shell.state.layout().tabs().iter();
            tabs.map(chats_of).collect()
        })
    }

    fn right_click(
        opened: &mut Opened,
        slot: usize,
    ) {
        let at = opened.window.debug_bounds(SLOTS[slot]).expect("a tab");
        let none = Modifiers::none();
        opened
            .window
            .simulate_mouse_down(at.center(), MouseButton::Right, none);
        opened
            .window
            .simulate_mouse_up(at.center(), MouseButton::Right, none);
        opened.window.run_until_parked();
    }

    fn pick(
        opened: &mut Opened,
        menus: &Menus,
        (slot, label): (usize, &'static str),
    ) {
        menus.wanted.set(Some(label));
        right_click(opened, slot);
        assert_eq!(menus.wanted.get(), None, "the menu was asked");
    }

    fn offered(menus: &Menus) -> Vec<String> {
        let popped = menus.popped.borrow();
        let entries = popped.last().expect("a menu").entries.iter();
        entries.filter_map(shown_as).collect()
    }

    fn shown_as(entry: &NativeEntry) -> Option<String> {
        let NativeEntry::Item { label, enabled, .. } = entry else {
            return None;
        };
        let mut off = " (off)";
        if *enabled {
            off = "";
        }
        Some(format!("{label}{off}"))
    }

    #[gpui::test]
    fn right_clicking_a_tab_offers_its_menu_without_activating_it(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        right_click(&mut opened, 0);
        let alone = [
            "Pin Tab",
            "Close",
            "Close Others (off)",
            "Reopen Closed Tab (off)",
        ];
        assert_eq!(offered(&menus), alone);
        open_chats(&mut opened, &["t2"]);
        let before = shown(&opened);
        right_click(&mut opened, 0);
        assert_eq!(offered(&menus)[2], "Close Others");
        assert_eq!(shown(&opened), before, "still the same tab");
    }

    fn shown(opened: &Opened) -> Option<String> {
        opened.shell.read_with(&opened.window, |shell, _| {
            shell.state.showing().map(chats_of)
        })
    }

    #[gpui::test]
    fn a_pinned_tab_leads_the_strip_and_unpinning_puts_it_first_of_the_rest(
        cx: &mut TestAppContext
    ) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2", "t3"]);
        pick(&mut opened, &menus, (1, "Pin Tab"));
        assert_eq!(order(&opened), ["t2", "t1", "t3"]);
        pick(&mut opened, &menus, (2, "Pin Tab"));
        assert_eq!(order(&opened), ["t2", "t3", "t1"], "after the pinned ones");
        pick(&mut opened, &menus, (0, "Unpin Tab"));
        assert_eq!(order(&opened), ["t3", "t2", "t1"], "first of the unpinned");
        right_click(&mut opened, 1);
        assert_eq!(offered(&menus)[0], "Pin Tab");
    }

    #[gpui::test]
    fn a_pinned_tab_shows_a_pin_that_does_not_close_it_where_its_x_was(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2"]);
        let slot = opened.window.debug_bounds(SLOTS[0]).expect("a tab");
        pick(&mut opened, &menus, (0, "Pin Tab"));
        let kept = opened.window.debug_bounds(SLOTS[0]).expect("a tab");
        assert_eq!(kept.size, slot.size, "the same size");
        let pin = opened.window.debug_bounds("tab-pin").expect("a pin");
        assert!(kept.contains(&pin.center()), "in the pinned tab");
        let close = opened.window.debug_bounds("tab-close").expect("an x");
        assert!(!kept.contains(&close.center()), "the other tab keeps its x");
        opened
            .window
            .simulate_click(pin.center(), Modifiers::none());
        opened.window.run_until_parked();
        assert_eq!(order(&opened), ["t1", "t2"], "nothing closed");
    }

    #[gpui::test]
    fn close_closes_a_pinned_tab_and_close_others_leaves_pinned_ones(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2", "t3"]);
        pick(&mut opened, &menus, (0, "Pin Tab"));
        pick(&mut opened, &menus, (1, "Close Others"));
        assert_eq!(order(&opened), ["t1", "t2"]);
        assert_eq!(
            shown(&opened).as_deref(),
            Some("t2"),
            "the kept tab is shown"
        );
        pick(&mut opened, &menus, (0, "Close"));
        assert_eq!(order(&opened), ["t2"]);
    }

    fn held_file(opened: &Opened) -> Option<PaneId> {
        let editor = PaneSpec::editor("t1", "src/a.ts").expect("an editor");
        opened.shell.read_with(&opened.window, |shell, _| {
            let found = shell.state.layout();
            let pane = found.find_pane(&editor.type_id, &editor.params);
            pane.map(|pane| pane.pane_id.clone())
        })
    }

    #[gpui::test]
    fn reopen_closed_tab_is_offered_once_there_is_something_to_reopen(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.open_spec(PaneSpec::editor("t1", "src/a.ts"), cx);
        });
        let pane = held_file(&opened).expect("opened");
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::ClosePane { pane }], cx);
        });
        opened.window.run_until_parked();
        pick(&mut opened, &menus, (0, "Reopen Closed Tab"));
        assert!(held_file(&opened).is_some(), "reopened");
        right_click(&mut opened, 0);
        assert_eq!(offered(&menus)[3], "Reopen Closed Tab (off)");
    }

    fn press_reopen(opened: &mut Opened) {
        opened
            .window
            .simulate_keystrokes(&keys_of(ShellCommand::ReopenClosedTab));
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_closed_view_tab_comes_back_where_it_was_with_its_pin_and_active(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2", "t3"]);
        pick(&mut opened, &menus, (1, "Pin Tab"));
        pick(&mut opened, &menus, (0, "Close"));
        assert_eq!(order(&opened), ["t1", "t3"]);
        pick(&mut opened, &menus, (1, "Reopen Closed Tab"));
        assert_eq!(order(&opened), ["t2", "t1", "t3"]);
        assert_eq!(shown(&opened).as_deref(), Some("t2"), "active");
        right_click(&mut opened, 0);
        assert_eq!(offered(&menus)[0], "Unpin Tab", "still pinned");
        assert_eq!(offered(&menus)[3], "Reopen Closed Tab (off)");
    }

    #[gpui::test]
    fn the_shortcut_brings_back_the_last_tab_after_it_closed(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        split(&mut opened);
        let before = layout_of(&opened).tabs().to_vec();
        let tab = before[0].id();
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_from_strip(&[Command::CloseTab { tab }], cx);
        });
        opened.window.run_until_parked();
        assert!(order(&opened).is_empty(), "the last tab closed");
        press_reopen(&mut opened);
        assert_eq!(layout_of(&opened).tabs(), before, "chats and split");
    }

    fn layout_of(opened: &Opened) -> layout::Layout {
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.state.layout().clone())
    }

    fn sidebar_offer(
        opened: &mut Opened,
        menus: &Menus,
    ) -> Option<String> {
        let at = opened
            .window
            .debug_bounds("sidebar-footer")
            .expect("a footer");
        let none = Modifiers::none();
        opened
            .window
            .simulate_mouse_down(at.center(), MouseButton::Right, none);
        opened
            .window
            .simulate_mouse_up(at.center(), MouseButton::Right, none);
        opened.window.run_until_parked();
        let mut offered = offered(menus).into_iter();
        offered.find(|entry| entry.starts_with("Reopen"))
    }

    #[gpui::test]
    fn the_sidebar_menu_offers_reopening_only_when_something_can_return(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        open_chats(&mut opened, &["t2"]);
        let off = Some("Reopen Closed Tab (off)".to_owned());
        assert_eq!(sidebar_offer(&mut opened, &menus), off);
        pick(&mut opened, &menus, (1, "Close"));
        let on = Some("Reopen Closed Tab".to_owned());
        assert_eq!(sidebar_offer(&mut opened, &menus), on);
        opened.space.delete("t2");
        assert_eq!(sidebar_offer(&mut opened, &menus), off, "deleted since");
        press_reopen(&mut opened);
        assert_eq!(order(&opened), ["t1"]);
    }

    #[gpui::test]
    fn reopening_a_tab_of_another_space_switches_to_it(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        opened.space.know(("far", OTHER));
        list_tabs(&mut opened, "project");
        open_chats(&mut opened, &["far"]);
        let far = opened.shell.read_with(&opened.window, |shell, _| {
            let tabs = shell.state.layout().tabs().iter();
            tabs.map(Tab::id).next_back().expect("the far tab")
        });
        switch_to(&mut opened, crate::shell::shell_view::test_support::SPACE);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.apply_guarded(vec![Command::CloseTab { tab: far }], cx);
        });
        press_reopen(&mut opened);
        let active = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.data.active_project());
        assert_eq!(active.as_ref().map(AsRef::as_ref), Some(OTHER));
    }

    fn split(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
    }

    fn press_close(opened: &mut Opened) {
        opened
            .window
            .simulate_keystrokes(&keys_of(ShellCommand::CloseTab));
        opened.window.run_until_parked();
    }

    fn chat_count(opened: &Opened) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, CHAT).len())
    }

    #[gpui::test]
    fn the_close_shortcut_closes_no_chat_of_a_pinned_split(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        split(&mut opened);
        assert_eq!(chat_count(&opened), 2, "a split view");
        pick(&mut opened, &menus, (0, "Pin Tab"));
        press_close(&mut opened);
        assert_eq!(order(&opened).len(), 1);
        assert_eq!(chat_count(&opened), 2, "the pinned split stays whole");
        pick(&mut opened, &menus, (0, "Unpin Tab"));
        press_close(&mut opened);
        assert_eq!(chat_count(&opened), 1, "as before once unpinned");
    }

    fn join_settings(shell: &mut ShellView) {
        let chat = shell.state.showing().expect("a chat tab");
        let (to, target) = (chat.id(), chat.pane_ids()[0].clone());
        let pane = shell.state.open_settings().expect("settings");
        let edge = layout::Edge::Right;
        let placement = Some(layout::Placement { target, edge });
        let focus = Command::FocusPane { pane: pane.clone() };
        let join = Command::MovePaneToTab {
            pane,
            to,
            placement,
        };
        shell.state.apply(vec![join, focus]);
    }

    fn split_with_settings(opened: &mut Opened) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            join_settings(shell);
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
    }

    fn settings_count(opened: &Opened) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, SETTINGS).len())
    }

    #[gpui::test]
    fn the_close_shortcut_keeps_settings_in_a_pinned_split(cx: &mut TestAppContext) {
        let menus = menus(cx);
        let mut opened = open_started_shell(cx);
        split_with_settings(&mut opened);
        assert_eq!((order(&opened).len(), settings_count(&opened)), (1, 1));
        pick(&mut opened, &menus, (0, "Pin Tab"));
        press_close(&mut opened);
        assert_eq!(settings_count(&opened), 1, "the pinned split stays whole");
        pick(&mut opened, &menus, (0, "Unpin Tab"));
        press_close(&mut opened);
        assert_eq!(settings_count(&opened), 0, "as before once unpinned");
    }

    #[gpui::test]
    fn close_others_stays_within_the_listed_tabs(cx: &mut TestAppContext) {
        for (scope, left) in [("project", vec!["t1", "far"]), ("all", vec!["t1"])] {
            let menus = menus(cx);
            let mut opened = listed(cx);
            opened.space.know(("far", OTHER));
            open_chats(&mut opened, &["far"]);
            switch_to(&mut opened, crate::shell::shell_view::test_support::SPACE);
            open_chats(&mut opened, &["t2"]);
            list_tabs(&mut opened, scope);
            pick(&mut opened, &menus, (0, "Close Others"));
            assert_eq!(order(&opened), left, "{scope}");
        }
    }
}

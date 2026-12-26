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
            entry("Picture-in-Picture", cx, move |this, _, cx| {
                this.float_tab(tab, cx);
            }),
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
        let shown = self.state.docked_showing().map(Tab::id);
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
    use crate::shell::shell_view::panel::navigation::spaces::strip::strip_space::test_support::{
        SLOTS, menus, offered, open_chats, order, pick, right_click, shown,
    };

    use gpui::{Modifiers, TestAppContext};

    use crate::shell::shell_view::test_support::open_started_shell;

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
            "Picture-in-Picture",
        ];
        assert_eq!(offered(&menus), alone);
        open_chats(&mut opened, &["t2"]);
        let before = shown(&opened);
        right_click(&mut opened, 0);
        assert_eq!(offered(&menus)[2], "Close Others");
        assert_eq!(shown(&opened), before, "still the same tab");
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
}

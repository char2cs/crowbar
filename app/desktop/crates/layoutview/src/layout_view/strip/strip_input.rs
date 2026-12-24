use std::rc::Rc;

use gpui::{Context, Entity};
use layout::PaneGroup;
use protocol::{PaneId, WindowHeader};

use crate::host::layout_event::LayoutEvent;
use crate::layout_view::LayoutView;
use ideshell::PaneStrip;
use ideshell::StripTab;
use ideshell::TabEnd;
use ideshell::TabLook;
use ideshell::TabState;
use ideshell::{TabAction, TabActions};

impl LayoutView {
    pub(crate) fn strip_for(
        &self,
        group: &PaneGroup,
        room: WindowHeader,
        cx: &mut Context<'_, Self>,
    ) -> Option<PaneStrip> {
        let anchor = group.active_tab().or_else(|| group.chat())?;
        let tabs = group
            .tabs()
            .iter()
            .map(|pane| self.strip_tab(group, pane, cx))
            .collect();
        let key = group.top()?.clone();
        let overflow = Self::overflow_of(&key, cx);
        Some(PaneStrip {
            scroll: self.strips.of(&key),
            key,
            split: Self::split_action(group, anchor, cx),
            close: Self::close_ide_action(anchor, cx),
            tabs,
            shown: group
                .tabs()
                .iter()
                .position(|pane| group.active_tab() == Some(pane)),
            reorder: Self::reorder_action(cx),
            add: Self::add_action(anchor, cx),
            keys: self.keys_action(group, cx),
            overflow,
            lead: room.inset,
            drag: (room.height > 0.0)
                .then(|| -> TabAction { Rc::new(|window, _| window.start_window_move()) }),
        })
    }

    fn strip_tab(
        &self,
        group: &PaneGroup,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> StripTab {
        let look = look_in(group, pane, self.look_of(pane));
        StripTab {
            pane: pane.clone(),
            look,
            state: state_in(group, pane),
            end: end_of(group, pane),
            menu: Self::tab_menu(pane, cx),
            actions: Self::actions_of(group, pane, cx),
            ringed: false,
        }
    }

    fn actions_of(
        group: &PaneGroup,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> TabActions {
        let remove = Self::strip_close_action(pane, cx);
        TabActions {
            select: Self::select_action(pane, cx),
            close: Self::end_action(group, pane, &remove, cx),
            remove,
            keep: Self::keep_action(group, pane, cx),
        }
    }

    fn end_action(
        group: &PaneGroup,
        pane: &PaneId,
        remove: &TabAction,
        cx: &mut Context<'_, Self>,
    ) -> TabAction {
        if group.is_pinned(pane) {
            return Self::unpin_action(pane, cx);
        }
        Rc::clone(remove)
    }

    pub(crate) fn select_action(
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> TabAction {
        Self::select_in(&cx.entity(), pane)
    }

    pub(crate) fn select_in(
        view: &Entity<Self>,
        pane: &PaneId,
    ) -> TabAction {
        let (view, pane) = (view.clone(), pane.clone());
        Rc::new(move |_, cx| view.update(cx, |_, cx| Self::emit_focus(&pane, cx)))
    }

    fn strip_close_action(
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) -> TabAction {
        let (view, pane) = (cx.entity(), pane.clone());
        Rc::new(move |_, cx| view.update(cx, |_, cx| Self::close(&pane, cx)))
    }

    fn emit_focus(
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(LayoutEvent::TabSelected { pane: pane.clone() });
    }

    pub(crate) fn look_of(
        &self,
        pane: &PaneId,
    ) -> TabLook {
        let known = self.tab.as_ref().and_then(|tab| tab.pane(pane));
        known.map_or_else(
            || TabLook::plain(pane.as_str().to_owned()),
            |instance| self.source.tab_look(instance),
        )
    }
}

fn end_of(
    group: &PaneGroup,
    pane: &PaneId,
) -> TabEnd {
    if group.is_pinned(pane) {
        return TabEnd::Unpin;
    }
    TabEnd::Close
}

pub(crate) fn state_in(
    group: &PaneGroup,
    pane: &PaneId,
) -> TabState {
    if group.active_tab() == Some(pane) {
        return TabState::Active;
    }
    TabState::Idle
}

fn look_in(
    group: &PaneGroup,
    pane: &PaneId,
    look: TabLook,
) -> TabLook {
    if group.preview() != Some(pane) {
        return look;
    }
    look.previewed()
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, MouseButton, TestAppContext, point, px};
    use layout::{Command, Layout};

    use super::*;
    use crate::test_support::{
        FakeSource, editor, in_tab_bar, open_with, pane_id, stacked_layout, strip_of,
    };

    const FIRST_TAB: f32 = 69.0;

    fn with_tab_by_the_chat() -> Layout {
        let mut layout = stacked_layout();
        let open = Command::OpenPaneInGroup {
            instance: editor("d"),
            onto: pane_id("a"),
            index: None,
        };
        layout.apply(open).expect("d by the chat");
        layout
    }

    #[gpui::test]
    fn every_group_has_a_strip_with_a_tab_per_editor_tab(cx: &mut TestAppContext) {
        let harness = open_with(cx, &stacked_layout(), FakeSource::starting_at_first_tab());
        let (view, cx) = (harness.view, harness.cx);
        let counts = view.update(cx, |view, cx| {
            ["a", "b", "c"].map(|pane| strip_of(view, &pane_id(pane), cx).map(|s| s.tabs.len()))
        });
        assert_eq!(counts, [Some(0), Some(2), Some(2)], "strips of a, b, c");
    }

    #[gpui::test]
    fn building_a_strip_reads_each_tab_look_once_however_many_tabs_it_holds(
        cx: &mut TestAppContext
    ) {
        let mut layout = stacked_layout();
        let opens = (0..30).map(|tab| Command::OpenPaneInGroup {
            instance: editor(&format!("t{tab}")),
            onto: pane_id("host"),
            index: None,
        });
        for open in opens {
            layout.apply(open).expect("another tab");
        }
        let source = FakeSource::starting_at_first_tab();
        let looked = Rc::clone(&source.looked);
        let harness = open_with(cx, &layout, source);
        let (view, cx) = (harness.view, harness.cx);
        looked.set(0);
        let tabs = view.update(cx, |view, cx| {
            strip_of(view, &pane_id("b"), cx).map(|strip| strip.tabs.len())
        });
        assert_eq!(tabs, Some(32), "b, c and thirty more");
        assert_eq!(looked.get(), 32, "one look per tab, none for menus");
    }

    #[gpui::test]
    fn no_tab_is_marked_shown_while_the_ide_menu_shows(cx: &mut TestAppContext) {
        let mut layout = with_tab_by_the_chat();
        let harness = open_with(cx, &layout, FakeSource::starting_at_first_tab());
        let (view, cx) = (harness.view, harness.cx);
        let before = view.update(cx, |view, cx| strip_of(view, &pane_id("a"), cx));
        layout
            .apply(Command::ShowIdeMenu { pane: pane_id("a") })
            .expect("the menu");
        view.update(cx, |view, cx| view.set_tab(layout.showing("").cloned(), cx));
        let after = view.update(cx, |view, cx| strip_of(view, &pane_id("a"), cx));
        let marked = [before, after].map(|strip| strip.expect("strip").shown);
        assert_eq!(marked, [Some(0), None]);
    }

    #[gpui::test]
    fn the_tab_actions_focus_and_close_and_the_bar_reorders_in_place(cx: &mut TestAppContext) {
        let source = FakeSource::starting_at_first_tab();
        let harness = open_with(cx, &with_tab_by_the_chat(), source);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        let opened = harness.opened;
        let strip = view
            .update(cx, |view, cx| strip_of(view, &pane_id("b"), cx))
            .expect("strip");
        let first = &strip.tabs[0].actions;
        cx.update(|window, cx| {
            (first.select)(window, cx);
            (first.close)(window, cx);
            (strip.reorder)(&pane_id("c"), 0, window, cx);
        });
        let expected = [
            Command::ClosePane { pane: pane_id("b") },
            Command::ReorderPane {
                pane: pane_id("c"),
                index: 0,
            },
        ];
        assert_eq!(commands.borrow().as_slice(), &expected, "close, reorder");
        assert_eq!(
            opened.borrow().as_slice(),
            &[LayoutEvent::TabSelected { pane: pane_id("b") }],
            "select hands the tab the keyboard"
        );
    }

    #[gpui::test]
    fn a_strip_tab_dragged_over_the_layout_never_offers_a_pane_drop(cx: &mut TestAppContext) {
        let harness = open_with(cx, &stacked_layout(), FakeSource::starting_at_first_tab());
        let (view, cx) = (harness.view, harness.cx);
        let tab = in_tab_bar(cx, FIRST_TAB);
        let none = Modifiers::none();
        cx.simulate_mouse_down(tab, MouseButton::Left, none);
        cx.simulate_mouse_move(tab + point(px(20.0), px(2.0)), MouseButton::Left, none);
        cx.simulate_mouse_move(tab + point(px(25.0), px(10.0)), MouseButton::Left, none);
        let dragging = view.read_with(cx, |view, _| view.drop.is_dragging());
        assert!(!dragging, "an editor tab only moves along its own bar");
    }

    #[gpui::test]
    fn clicking_a_tab_of_an_unfocused_group_focuses_that_tab_and_nothing_else(
        cx: &mut TestAppContext
    ) {
        let mut layout = stacked_layout();
        layout
            .apply(Command::FocusPane { pane: pane_id("a") })
            .unwrap();
        let harness = open_with(cx, &layout, FakeSource::starting_at_first_tab());
        let (cx, opened) = (harness.cx, harness.opened);
        let commands = harness.commands;
        let tab = in_tab_bar(cx, FIRST_TAB);
        cx.simulate_mouse_down(tab, MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_up(tab, MouseButton::Left, Modifiers::none());
        assert_eq!(
            opened.borrow().as_slice(),
            &[LayoutEvent::TabSelected { pane: pane_id("b") }],
            "the press selects the tab"
        );
        assert!(
            commands.borrow().is_empty(),
            "the pane press behind the tab must not undo it"
        );
    }

    #[gpui::test]
    fn a_tab_lifted_from_behind_the_shown_one_still_lands_once_it_is_shown(
        cx: &mut TestAppContext
    ) {
        let mut layout = stacked_layout();
        let harness = open_with(cx, &layout, FakeSource::starting_at_first_tab());
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        let tab = in_tab_bar(cx, FIRST_TAB);
        let none = Modifiers::none();
        cx.simulate_mouse_down(tab, MouseButton::Left, none);
        cx.simulate_mouse_move(tab + point(px(10.0), px(0.0)), MouseButton::Left, none);
        layout
            .apply(Command::FocusPane { pane: pane_id("b") })
            .expect("the lift shows b");
        view.update(cx, |view, cx| {
            view.set_tab(layout.showing("").cloned(), cx);
        });
        cx.run_until_parked();
        let past_c = tab + point(px(400.0), px(0.0));
        cx.simulate_mouse_move(past_c, MouseButton::Left, none);
        cx.simulate_mouse_up(past_c, MouseButton::Left, none);
        let landed = Command::ReorderPane {
            pane: pane_id("b"),
            index: 1,
        };
        assert!(
            commands.borrow().contains(&landed),
            "{:?}",
            commands.borrow()
        );
    }
}

use std::rc::Rc;

use gpui::Context;
use layout::{Command, TabId};

use crate::strip::event::Event;
use crate::tab::CloseAction;
use crate::tab_bar::TabBar;

impl TabBar {
    pub(crate) fn close_unpinned(
        &self,
        index: usize,
        cx: &mut Context<'_, Self>,
    ) {
        let idle = self.press.is_none() && self.drag.is_none();
        let Some(tab) = self.tabs.get(index).filter(|tab| idle && !tab.pinned) else {
            return;
        };
        cx.emit(Event::Apply(vec![Command::CloseTab { tab: tab.id }]));
    }

    pub(crate) fn close_action(
        tab: TabId,
        cx: &mut Context<'_, Self>,
    ) -> CloseAction {
        let view = cx.entity();
        let close = vec![Command::CloseTab { tab }];
        Rc::new(move |_, cx| {
            view.update(cx, |_, cx| cx.emit(Event::Apply(close.clone())));
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, MouseButton, TestAppContext, point, px};

    use super::*;
    use crate::test_support::{open, pinned, view};

    #[gpui::test]
    fn a_middle_click_closes_an_unpinned_tab_and_leaves_a_pinned_one(cx: &mut TestAppContext) {
        const CASES: [(f32, usize); 2] = [(120.0, 0), (360.0, 1)];
        let tabs = vec![pinned(1, &["a"]), view(2, &["b"])];
        let harness = open(cx, tabs, 2);
        let cx = harness.cx;
        for (at, closed) in CASES {
            harness.events.borrow_mut().clear();
            let over = point(px(at), px(21.0));
            cx.simulate_mouse_down(over, MouseButton::Middle, Modifiers::none());
            cx.run_until_parked();
            let close = Command::CloseTab { tab: TabId(2) };
            let wanted = vec![Event::Apply(vec![close]); closed];
            assert_eq!(*harness.events.borrow(), wanted, "at {at}");
        }
    }

    #[gpui::test]
    fn a_middle_click_while_a_tab_is_held_closes_nothing(cx: &mut TestAppContext) {
        let tabs = vec![view(1, &["a"]), view(2, &["b"])];
        let harness = open(cx, tabs, 2);
        let cx = harness.cx;
        let over = point(px(120.0), px(21.0));
        cx.simulate_mouse_down(over, MouseButton::Left, Modifiers::none());
        cx.run_until_parked();
        harness.events.borrow_mut().clear();
        cx.simulate_mouse_down(over, MouseButton::Middle, Modifiers::none());
        cx.run_until_parked();
        assert_eq!(*harness.events.borrow(), Vec::new());
    }
}

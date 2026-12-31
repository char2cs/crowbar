use protocol::PaneId;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::reconcile::Keyboard;
use crate::pane_host::reconcile::focus::key_holder::KeyHolder;
use crate::pane_host::slot::Slot;

impl PaneHost {
    pub fn apply_keyboard(&mut self) -> Result<()> {
        let held = self.handed.take();
        let page = self.keyboard.page(self.focused.as_ref()).cloned();
        match page.filter(|pane| self.keyboard_page(pane).is_some()) {
            Some(pane) => self.hand_focus_to_page(&pane),
            None => self.hand_focus_to_native(held),
        }
    }

    pub(crate) fn settle_keyboard(
        &mut self,
        held_by: &Keyboard,
    ) -> Result<()> {
        if *held_by == self.keyboard {
            return self.hand_focus_to_native(self.handed);
        }
        self.apply_keyboard()
    }

    fn keyboard_page(
        &self,
        pane: &PaneId,
    ) -> Option<&Slot> {
        let runtime = self.panes.get(pane)?;
        if !runtime.is_visible() {
            return None;
        }
        runtime.slot.and_then(|id| self.pool.get(id))
    }

    pub(crate) fn hand_focus_to_page(
        &mut self,
        pane: &PaneId,
    ) -> Result<()> {
        let Some(slot) = self.keyboard_page(pane) else {
            return Ok(());
        };
        let page = KeyHolder::Page(slot.handle.id());
        if self.handed == Some(page) {
            return Ok(());
        }
        slot.handle.focus()?;
        self.handed = Some(page);
        Ok(())
    }

    fn hand_focus_to_native(
        &mut self,
        held: Option<KeyHolder>,
    ) -> Result<()> {
        let page = self.keyboard.page(self.focused.as_ref());
        let page = page.and_then(|pane| self.panes.get(pane));
        let page_keeps_it = page.is_none_or(|runtime| runtime.slot.is_some());
        if page_keeps_it && self.keyboard != Keyboard::Shell {
            return Ok(());
        }
        let window = self.key.map(KeyHolder::Window);
        if self.handed == window {
            return Ok(());
        }
        let holds = |slot: &&Slot| held == Some(KeyHolder::Page(slot.handle.id()));
        let in_key_window = || {
            self.pool
                .slots()
                .filter(|slot| Some(slot.parent) == self.key)
        };
        let holder = in_key_window().find(holds);
        let Some(holder) = holder.or_else(|| in_key_window().next()) else {
            return Ok(());
        };
        holder.handle.focus_parent()?;
        self.handed = window;
        Ok(())
    }

    pub(crate) fn page_took_keys(
        &mut self,
        pane: &PaneId,
    ) {
        self.handed = self
            .slot_of(pane)
            .ok()
            .map(|slot| KeyHolder::Page(slot.handle.id()));
    }
}

#[cfg(test)]
mod tests {
    use layout::PaneInstance;
    use protocol::{PaneId, Params};
    use webview::{Call, PageEvent};

    use super::*;
    use crate::catalog::{PaneKind, PaneLifecycle, PaneType};
    use crate::pane_host::Overlays;
    use crate::test_support::{Fixture, browser_at, fixture, instance, pane_type, register};

    #[test]
    fn the_keyboard_goes_back_to_its_owner() {
        let cases = [
            ("the page holds the keyboard", Keyboard::Pane, Some("focus")),
            (
                "a page outside the layout holds it",
                Keyboard::Panel(PaneId::new("p1").unwrap()),
                Some("focus"),
            ),
            (
                "the shell holds the keyboard",
                Keyboard::Shell,
                Some("focus_parent"),
            ),
        ];
        for (name, keyboard, wanted) in cases {
            let mut f = fixture();
            let panes = [instance("p1", "core.chat")];
            f.sync(&panes, &["p1"], Some("p1"));
            register(&mut f, "p1", "core.chat");
            f.sync_with(&panes, &["p1"], (Some("p1"), keyboard));
            let before = f.mock.calls().len();
            f.host.apply_keyboard().unwrap();
            let focus_calls: Vec<&str> = f.mock.calls()[before..]
                .iter()
                .filter_map(focus_call)
                .collect();
            assert_eq!(focus_calls, Vec::from_iter(wanted), "{name}");
        }
    }

    #[test]
    fn the_page_that_holds_the_keyboard_is_the_one_that_lets_go() {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat"), instance("p2", "core.chat")];
        for held in ["p2", "p1"] {
            let page = PaneId::new(held).unwrap();
            f.sync_with(&panes, &["p1", "p2"], (None, Keyboard::Panel(page.clone())));
            f.sync_with(&panes, &["p1", "p2"], (None, Keyboard::Shell));
            let id = f.host.handle(&page).unwrap().id();
            let last = f
                .mock
                .calls()
                .into_iter()
                .rfind(|call| focus_call(call).is_some());
            assert!(
                matches!(last, Some(Call::FocusParent { id: told }) if told == id),
                "{held}"
            );
        }
    }

    fn keys_while_typing(
        focused: Option<&str>,
        spared: Option<&str>,
    ) -> Vec<&'static str> {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat")];
        f.sync(&panes, &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        let before = f.mock.calls().len();
        let overlays = Overlays {
            spared: spared.map(|pane| PaneId::new(pane).unwrap()),
            typing: true,
            ..Overlays::default()
        };
        f.sync_typing(&panes, focused, overlays);
        f.host.apply_keyboard().unwrap();
        f.mock.calls()[before..]
            .iter()
            .filter_map(focus_call)
            .collect()
    }

    #[test]
    fn a_native_text_field_takes_the_keyboard_whatever_the_layout_focuses() {
        let cases = [
            ("a focused page", Some("p1"), None),
            ("a spared page", Some("p1"), Some("p1")),
            ("nothing focused", None, None),
        ];
        for (name, focused, spared) in cases {
            let calls = keys_while_typing(focused, spared);
            assert_eq!(calls, ["focus_parent", "focus_parent"], "{name}");
        }
    }

    #[test]
    fn the_active_page_takes_the_keyboard_back_when_the_shell_hands_it_over() {
        let cases = [
            ("handed from the shell", Keyboard::Shell, vec!["focus"]),
            ("already the page's", Keyboard::Pane, vec![]),
        ];
        for (name, held_by, wanted) in cases {
            let mut f = fixture();
            let panes = [instance("p1", "core.chat")];
            f.sync(&panes, &["p1"], Some("p1"));
            register(&mut f, "p1", "core.chat");
            f.sync_with(&panes, &["p1"], (Some("p1"), held_by));
            let before = f.mock.calls().len();
            f.sync_with(&panes, &["p1"], (Some("p1"), Keyboard::Pane));
            let focus_calls: Vec<&str> = f.mock.calls()[before..]
                .iter()
                .filter_map(focus_call)
                .collect();
            assert_eq!(focus_calls, wanted, "{name}");
        }
    }

    #[test]
    fn a_browser_page_takes_the_keyboard_without_registering() {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::Parkable))
            .unwrap();
        let panes = [browser_at("b1", "https://example.com/")];
        f.sync_with(&panes, &["b1"], (Some("b1"), Keyboard::Pane));
        let before = f.mock.calls().len();
        f.host.apply_keyboard().unwrap();
        let focus_calls: Vec<&str> = f.mock.calls()[before..]
            .iter()
            .filter_map(focus_call)
            .collect();
        assert_eq!(focus_calls, ["focus"]);
    }

    #[test]
    fn a_native_pane_that_hides_the_page_takes_the_keyboard_from_it() {
        let mut f = fixture();
        f.host.registry_mut().register(native_type()).unwrap();
        let panes = [instance("c1", "core.chat"), instance("n1", "core.native")];
        f.sync(&panes, &["c1"], Some("c1"));
        register(&mut f, "c1", "core.chat");
        f.sync_with(&panes, &["c1"], (Some("c1"), Keyboard::Pane));
        let before = f.mock.calls().len();
        f.sync(&panes, &["n1"], Some("n1"));
        let focus_calls: Vec<&str> = f.mock.calls()[before..]
            .iter()
            .filter_map(focus_call)
            .collect();
        assert_eq!(
            focus_calls,
            ["focus_parent"],
            "the hidden chat kept the keys the terminal opened over it"
        );
    }

    fn keys_handed(
        f: &Fixture,
        from: usize,
    ) -> Vec<&'static str> {
        let calls = f.mock.calls();
        calls[from..].iter().filter_map(focus_call).collect()
    }

    #[test]
    fn a_keyboard_that_stays_where_it_is_is_never_handed_over_again() {
        let cases = [
            ("the shell's", "c1", Keyboard::Shell),
            ("a native pane's", "n1", Keyboard::Pane),
            ("a page's", "c1", Keyboard::Pane),
        ];
        for (name, shown, keyboard) in cases {
            let mut f = fixture();
            f.host.registry_mut().register(native_type()).unwrap();
            let panes = [instance("c1", "core.chat"), instance("n1", "core.native")];
            f.sync(&panes, &["c1"], Some("c1"));
            register(&mut f, "c1", "core.chat");
            f.sync_with(&panes, &[shown], (Some(shown), keyboard.clone()));
            let settled = f.mock.calls().len();
            let moved = |thread| [about(thread), instance("n1", "core.native")];
            f.sync_with(&moved("1"), &[shown], (Some(shown), keyboard.clone()));
            f.sync_with(&moved("2"), &[shown], (Some(shown), keyboard));
            assert_eq!(keys_handed(&f, settled), Vec::<&str>::new(), "{name}");
        }
    }

    #[test]
    fn a_page_that_takes_the_keys_by_itself_gives_them_back_to_the_field_in_use() {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat")];
        f.sync(&panes, &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        f.sync_with(&panes, &["p1"], (Some("p1"), Keyboard::Shell));
        let settled = f.mock.calls().len();
        let view = f.view_of("p1");
        f.mock.simulate_page(view, PageEvent::Pressed).unwrap();
        while let Ok(inbound) = f.host.inbox().try_recv() {
            f.host.handle_ipc(inbound, &f.layout).unwrap();
        }
        f.sync_with(&panes, &["p1"], (Some("p1"), Keyboard::Shell));
        assert_eq!(keys_handed(&f, settled), ["focus_parent"]);
    }

    fn about(thread: &str) -> PaneInstance {
        PaneInstance {
            params: Params::default().with("threadId", thread).unwrap(),
            ..instance("c1", "core.chat")
        }
    }

    fn native_type() -> PaneType {
        PaneType {
            kind: PaneKind::Native,
            ..pane_type("core.native", PaneLifecycle::KeepAlive)
        }
    }

    fn focus_call(call: &Call) -> Option<&'static str> {
        match call {
            Call::Focus { .. } => Some("focus"),
            Call::FocusParent { .. } => Some("focus_parent"),
            _ => None,
        }
    }
}

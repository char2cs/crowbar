use layout::Layout;
use protocol::PaneId;

use crate::pane_host::reconcile::focus::covered::Covered;
use crate::pane_host::reconcile::focus::keyboard::Keyboard;
use crate::pane_host::reconcile::pane_window::PaneWindow;
use crate::pane_host::reconcile::report::pane_kinds::PaneKinds;
use crate::pane_host::reconcile::visible_pane::VisiblePane;

#[derive(Debug, Clone)]
pub struct LayoutSnapshot<'a> {
    pub layout: &'a Layout,
    pub key: PaneWindow,
    pub others: Vec<PaneWindow>,
    pub focused: Option<PaneId>,
    pub keyboard: Keyboard,
    pub kinds: &'a dyn PaneKinds,
}

impl<'a> LayoutSnapshot<'a> {
    #[must_use]
    pub fn from_layout(
        layout: &'a Layout,
        key: PaneWindow,
    ) -> Self {
        Self {
            layout,
            key,
            others: Vec::new(),
            focused: None,
            keyboard: Keyboard::default(),
            kinds: &(),
        }
    }

    #[must_use]
    pub fn with_window(
        mut self,
        window: PaneWindow,
    ) -> Self {
        self.others.push(window);
        self
    }

    #[must_use]
    pub fn with_focus(
        mut self,
        focused: Option<PaneId>,
    ) -> Self {
        self.focused = focused;
        self
    }

    #[must_use]
    pub fn with_keyboard(
        mut self,
        keyboard: Keyboard,
    ) -> Self {
        self.keyboard = keyboard;
        self
    }

    #[must_use]
    pub fn with_kinds(
        mut self,
        kinds: &'a dyn PaneKinds,
    ) -> Self {
        self.kinds = kinds;
        self
    }

    pub(crate) fn pane_ids(&self) -> impl Iterator<Item = PaneId> + '_ {
        self.layout.pane_ids()
    }

    pub(crate) fn windows(&self) -> impl Iterator<Item = &PaneWindow> {
        std::iter::once(&self.key).chain(&self.others)
    }

    pub(crate) fn shown(&self) -> impl Iterator<Item = &VisiblePane> {
        self.windows().flat_map(|window| &window.visible)
    }

    pub(crate) fn wanted_keyboard(&self) -> Keyboard {
        let overlays = &self.key.overlays;
        match overlays.covered {
            _ if overlays.typing => Keyboard::Shell,
            _ if overlays.spares(self.focused.as_ref()) => self.keyboard.in_dialog(),
            Covered::Nothing => self.keyboard.clone(),
            Covered::Everything | Covered::Areas(_) => Keyboard::Shell,
        }
    }

    pub(crate) fn lists(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.shown().any(|shown| &shown.pane == pane)
    }
}

#[cfg(test)]
mod tests {
    use layout::{Command, PaneInstance, TabId};
    use protocol::{PaneState, PaneTypeId, Params};
    use webview::{Bounds, ParentWindow};

    use super::*;
    use crate::pane_host::reconcile::Overlays;

    fn chat(id: &str) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(id).unwrap(),
            type_id: PaneTypeId::new("core.chat").unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        }
    }

    fn open(
        tab: u64,
        id: &str,
    ) -> Command {
        Command::OpenPane {
            tab: TabId(tab),
            instance: chat(id),
            placement: None,
        }
    }

    fn bounds() -> Bounds {
        Bounds {
            x: 1.0,
            y: 2.0,
            width: 3.0,
            height: 4.0,
        }
    }

    fn layout() -> Layout {
        let mut layout = Layout::default();
        for command in [
            Command::AddTab {
                id: TabId(1),
                title: "a".into(),
                space: layout::SpaceId::default(),
            },
            open(1, "p1"),
            open(1, "p2"),
            Command::AddTab {
                id: TabId(2),
                title: "b".into(),
                space: layout::SpaceId::default(),
            },
            open(2, "p3"),
            Command::ActivateTab { tab: TabId(1) },
        ] {
            layout.apply(command).unwrap();
        }
        layout
    }

    #[test]
    fn lists_every_pane_and_the_focus_it_was_given() {
        let hole = VisiblePane::whole(
            PaneId::new("p1").unwrap(),
            bounds(),
            webview::Corners::default(),
        );
        let layout = layout();
        let focus = layout.showing("").and_then(|tab| tab.focused().cloned());
        let main = PaneWindow::new(ParentWindow::X11(5), vec![hole.clone()]);
        let snapshot = LayoutSnapshot::from_layout(&layout, main).with_focus(focus);
        assert_eq!(snapshot.pane_ids().count(), 3, "all tabs");
        assert_eq!(snapshot.key.visible, [hole], "the holes the shell gave");
        assert_eq!(
            snapshot.focused.as_ref().map(PaneId::as_str),
            Some("p2"),
            "the focus it was given"
        );
    }

    #[test]
    fn an_empty_layout_has_nothing_to_show() {
        let layout = Layout::default();
        let main = PaneWindow::new(ParentWindow::X11(1), Vec::new());
        let snapshot = LayoutSnapshot::from_layout(&layout, main);
        assert!(
            snapshot.pane_ids().next().is_none()
                && snapshot.windows().all(|window| window.visible.is_empty())
                && snapshot.focused.is_none(),
            "empty"
        );
    }

    #[test]
    fn a_pane_is_listed_by_whichever_window_shows_it_the_key_window_first() {
        let layout = layout();
        let pane = |id| PaneId::new(id).unwrap();
        let hole = |id| VisiblePane::whole(pane(id), bounds(), webview::Corners::default());
        let main = PaneWindow::new(ParentWindow::X11(1), vec![hole("p1")]);
        let floating = PaneWindow::new(ParentWindow::X11(2), vec![hole("p3")]);
        let snapshot = LayoutSnapshot::from_layout(&layout, main).with_window(floating);
        let parents: Vec<ParentWindow> = snapshot.windows().map(|window| window.parent).collect();
        assert_eq!(parents, [ParentWindow::X11(1), ParentWindow::X11(2)]);
        let cases = [("p1", true), ("p2", false), ("p3", true)];
        for (id, listed) in cases {
            assert_eq!(snapshot.lists(&pane(id)), listed, "{id}");
        }
    }

    fn keyboards() -> [(&'static str, Overlays, Keyboard); 3] {
        let covered = Overlays {
            covered: Covered::Everything,
            ..Overlays::default()
        };
        let typing = Overlays {
            typing: true,
            ..Overlays::default()
        };
        [
            ("uncovered", Overlays::default(), Keyboard::Pane),
            ("covered", covered, Keyboard::Shell),
            ("typing in the shell", typing, Keyboard::Shell),
        ]
    }

    fn keyboard_under(overlays: Overlays) -> Keyboard {
        let layout = Layout::default();
        let main = PaneWindow::new(ParentWindow::X11(1), Vec::new()).with_overlays(overlays);
        let snapshot = LayoutSnapshot::from_layout(&layout, main).with_keyboard(Keyboard::Pane);
        snapshot.wanted_keyboard()
    }

    #[test]
    fn the_key_window_s_overlays_decide_who_holds_the_keyboard() {
        for (name, overlays, wanted) in keyboards() {
            assert_eq!(keyboard_under(overlays), wanted, "{name}");
        }
    }
}

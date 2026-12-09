use gpui::{AnyWindowHandle, App, Entity, FocusHandle, WindowId};
use layoutview::LayoutView;
use sidebarview::Sidebar;

use crate::panes::frozen::frozen_layer::FrozenLayer;
use crate::shell::window::backdrop::Backdrop;
use crate::shell::window::chrome;

pub(crate) struct Pip {
    pub(super) window: AnyWindowHandle,
    pub(super) layout: Entity<LayoutView>,
    pub(super) sidebar: Entity<Sidebar>,
    pub(super) frozen: Entity<FrozenLayer>,
    pub(super) backdrop: Entity<Backdrop>,
    pub(super) focus: FocusHandle,
    pub(super) cover: Entity<ui::Cover>,
    pub(super) follower: store::Follower,
    pub(super) placement: Option<(webview::ParentWindow, webview::Bounds)>,
    pub(super) width: f32,
    pub(super) dressed: Option<(gradient::SpaceTheme, gradient::Conditions)>,
    pub(super) corner: Option<protocol::WindowHeader>,
}

impl Pip {
    pub(super) fn id(&self) -> WindowId {
        self.window.window_id()
    }

    pub(super) fn show(
        &self,
        (shown, active): (Option<layout::Tab>, Option<String>),
        cx: &mut App,
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.set_active_file(active, cx));
        self.wear_chrome(cx);
        self.layout.update(cx, |view, cx| view.set_tab(shown, cx));
    }

    pub(super) fn wear_chrome(
        &self,
        cx: &mut App,
    ) {
        let (mut chrome, _) = chrome::of(&self.sidebar.read(cx).preferences());
        chrome.corner = self.corner;
        self.layout
            .update(cx, |view, cx| view.set_chrome(chrome, cx));
    }

    pub(super) fn parent(&self) -> Option<webview::ParentWindow> {
        self.placement.map(|(parent, _)| parent)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::shell::shell_view::pips::test_support::{
        FLOATING, MAIN, float, moved_to, tabs, with_two_tabs,
    };

    #[gpui::test]
    fn a_floating_window_shows_the_page_of_its_tab(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let home = moved_to(&opened, MAIN);
        let _pip = float(&mut opened, tab);
        assert_eq!(moved_to(&opened, FLOATING), 1, "the page moved, not copied");
        assert_eq!(moved_to(&opened, MAIN), home, "the docked page stayed");
    }

    #[gpui::test]
    fn a_file_dropped_on_a_floating_page_reaches_that_page(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let pip = float(&mut opened, tab);
        let floated = opened.mock.calls().into_iter().find_map(|call| match call {
            webview::Call::Reparent { id, parent } if parent == FLOATING => Some(id),
            _ => None,
        });
        let page = floated.expect("the floating page");
        let dropped = webview::PageEvent::FilesDropped {
            paths: vec!["/a/notes.md".into()],
            x: 1.0,
            y: 2.0,
        };
        opened.mock.simulate_page(page, dropped).unwrap_or_default();
        pip.run_until_parked();
        let told = |call: &webview::Call| match call {
            webview::Call::Eval { id, script } => script.contains("notes.md").then_some(*id),
            _ => None,
        };
        let told: Vec<webview::Id> = opened.mock.calls().iter().filter_map(told).collect();
        assert_eq!(told, [page], "the floating page heard the drop");
    }
}

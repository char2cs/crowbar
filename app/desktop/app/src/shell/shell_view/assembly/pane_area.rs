use gpui::{AnyWindowHandle, App, Entity, Pixels, Size, Window};
use protocol::PaneId;

use crate::panes::frozen::frozen_layer::FrozenLayer;
use crate::shell::shell_view::pips::{Pips, WindowSpot};
use crate::shell::shell_view::swipe::ide_swipe_driver::IdeSwipeDriver;

pub(crate) struct PaneArea {
    pub(crate) window: AnyWindowHandle,
    pub(crate) placement: Option<(webview::ParentWindow, webview::Bounds)>,
    pub(crate) cover: Entity<ui::Cover>,
    pub(crate) frozen: Entity<FrozenLayer>,
    pub(crate) composer: Option<PaneId>,
    pub(crate) viewport: Size<Pixels>,
    pub(crate) spot: WindowSpot,
    pub(crate) swipes: IdeSwipeDriver,
    pub(crate) pips: Pips,
}

impl PaneArea {
    pub(crate) fn unplaced(
        window: &Window,
        frozen: Entity<FrozenLayer>,
        cx: &mut App,
    ) -> Self {
        Self {
            window: window.window_handle(),
            placement: None,
            cover: ui::Cover::of(window, cx),
            frozen,
            composer: None,
            viewport: window.viewport_size(),
            spot: WindowSpot::of(window, cx),
            swipes: IdeSwipeDriver::default(),
            pips: Pips::default(),
        }
    }
}

#[cfg(test)]
mod tests {
    use crate::shell::shell_view::tests::open_started_shell;
    use gpui::{AppContext as _, TestAppContext};

    use super::*;

    #[gpui::test]
    fn the_panes_follow_the_cover_the_window_s_overlays_open_in(cx: &mut TestAppContext) {
        let window = cx.add_empty_window();
        let (area, cover) = window.update(|window, cx| {
            let frozen = cx.new(|_| FrozenLayer::default());
            (
                PaneArea::unplaced(window, frozen, cx),
                ui::Cover::of(window, cx),
            )
        });
        assert!(
            area.placement.is_none(),
            "placed once the window reports it"
        );
        assert_eq!(area.cover, cover);
    }

    fn cuts(mock: &webview::MockPlatform) -> Vec<Option<webview::Bounds>> {
        let cut = |call: &webview::Call| match call {
            webview::Call::SetCutout { hole, .. } => Some(*hole),
            _ => None,
        };
        mock.calls().iter().filter_map(cut).collect()
    }

    #[gpui::test]
    fn hovering_a_split_pane_cuts_its_handle_out_of_the_web_view_under_it(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let pane = opened.pane.clone();
        let layout = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.layout.clone());
        let tab = layout
            .read_with(&opened.window, |view, _| view.shown_tab())
            .expect("a tab");
        let placement = layout::Placement {
            target: pane.clone(),
            edge: layout::Edge::Right,
        };
        let chat = "t2".into();
        let open = layoutview::LayoutEvent::OpenChat {
            chat,
            tab,
            placement,
        };
        layout.update(&mut opened.window, |_, cx| cx.emit(open));
        opened.window.run_until_parked();
        let before = cuts(&opened.mock).len();
        layout.update(&mut opened.window, |view, cx| view.page_entered(&pane, cx));
        opened.window.run_until_parked();
        let hole = cuts(&opened.mock).get(before).copied().flatten();
        assert!(
            hole.is_some(),
            "the handle's hole is cut from the page under it"
        );
        layout.update(&mut opened.window, |view, cx| view.page_left(&pane, cx));
        opened.window.run_until_parked();
        assert_eq!(cuts(&opened.mock).last(), Some(&None), "whole again");
    }
}

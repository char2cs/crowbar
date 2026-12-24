use gpui::{AnyWindowHandle, App, Entity, Pixels, Size, Window};

use crate::panes::strip::frozen::frozen_layer::FrozenLayer;
use crate::shell::shell_view::drive::hosts::swipe::motion::ide_swipe_driver::IdeSwipeDriver;
use crate::shell::shell_view::pips::Pips;
use crate::shell::shell_view::pips::WindowSpot;

pub(crate) struct PaneArea {
    pub(crate) window: AnyWindowHandle,
    pub(crate) placement: Option<(webview::ParentWindow, webview::Bounds)>,
    pub(crate) cover: Entity<ui::Cover>,
    pub(crate) frozen: Entity<FrozenLayer>,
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
            viewport: window.viewport_size(),
            spot: WindowSpot::of(window, cx),
            swipes: IdeSwipeDriver::default(),
            pips: Pips::default(),
        }
    }
}

#[cfg(test)]
mod tests {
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
}

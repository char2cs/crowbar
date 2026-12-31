use gpui::{Bounds, point, px, size};
use protocol::{PaneId, WishAnchor};
use sheet::Frame;
use stage::Page;
use webview::{Call, KeyboardMotion};

use crate::test_support::screen::Screen;
use crate::workspace::pane::page::pages::Place;

const HEADER: f32 = 56.0;
const WIDTH: f32 = 402.0;
const MOTION: KeyboardMotion = KeyboardMotion {
    seconds: 0.25,
    curve: 7,
};

fn below_the_header(height: f32) -> Place {
    let bounds = Bounds::new(point(px(0.0), px(HEADER)), size(px(WIDTH), px(height)));
    (bounds, bounds)
}

impl Screen<'_> {
    pub(crate) fn place_the_chat(
        &mut self,
        height: f32,
    ) {
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.place(Page::Thread, Some(below_the_header(height)), cx);
        });
    }

    pub(crate) fn raise_the_keyboard(
        &mut self,
        height: f32,
    ) {
        self.workspace.update(self.cx, |workspace, _| {
            workspace.place_with_keyboard(Page::Thread, below_the_header(height), MOTION);
        });
    }

    pub(crate) fn moves_of_the_chat(&mut self) -> Vec<f64> {
        let chat = self.chat();
        let view = self.view_of(&chat);
        let calls = self.doubles.mock.calls().into_iter();
        let moves = calls.filter_map(|call| match call {
            Call::Place { id, placement } | Call::PlaceWithKeyboard { id, placement, .. } => {
                (Some(id) == view).then_some(placement.page.height)
            },
            _ => None,
        });
        moves.filter(|height| *height > 0.0).collect()
    }

    pub(crate) fn frame_in(
        &self,
        pane: &PaneId,
        within: WishAnchor,
    ) -> Frame {
        let workspace = self.workspace.clone();
        self.cx.read(|cx| workspace.read(cx).frame_in(pane, within))
    }

    pub(crate) fn is_loading(
        &self,
        page: Page,
    ) -> bool {
        let workspace = self.workspace.clone();
        self.cx.read(|cx| workspace.read(cx).is_loading(page))
    }
}

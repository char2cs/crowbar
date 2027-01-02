use gpui::{Bounds, point, px, size};
use panehost::{Keyboard, ModalPage, VisiblePane};
use protocol::{PaneId, WishAnchor};
use sheet::Frame;
use stage::Page;
use stageview::WebPlace;
use ui::Theme;
use webview::{Call, CardSide, Corners, KeyboardMotion, Touches};

use crate::test_support::hole::uncovered;
use crate::test_support::screen::Screen;
use crate::workspace::Workspace;
use crate::workspace::pane::page::pages::Cover;

type Covered = (Option<f32>, Option<Touches>, Option<Option<CardSide>>);

const HEADER: f32 = 56.0;
const WIDTH: f32 = 402.0;
const MOTION: KeyboardMotion = KeyboardMotion {
    seconds: 0.25,
    curve: 7,
};

fn below_the_header(
    height: f32,
    covered: f32,
) -> WebPlace {
    let bounds = Bounds::new(point(px(0.0), px(HEADER)), size(px(WIDTH), px(height)));
    WebPlace {
        covered: px(covered),
        ..uncovered(bounds, bounds)
    }
}

impl Screen<'_> {
    pub(crate) fn place_the_chat(
        &mut self,
        height: f32,
    ) {
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.place(Page::Thread, Some(below_the_header(height, 0.0)), cx);
        });
    }

    pub(crate) fn has_the_look(
        &mut self,
        page: &PaneId,
    ) -> bool {
        self.wears(page, ideshell::ground_tokens_of)
    }

    pub(crate) fn wears(
        &mut self,
        page: &PaneId,
        colors: fn(Theme) -> protocol::Result<protocol::ThemeTokens>,
    ) -> bool {
        let theme = self.cx.update(|window, cx| Theme::of(window, cx));
        let tokens = colors(theme.settled()).expect("the colors");
        let words = serde_json::to_string(&tokens).expect("the colors");
        let sent = serde_json::Value::from(words).to_string();
        self.told(page).contains(sent.trim_matches('"'))
    }

    pub(crate) fn raise_the_keyboard(
        &mut self,
        (height, covered): (f32, f32),
    ) {
        self.workspace.update(self.cx, |workspace, _| {
            let place = below_the_header(height, covered);
            workspace.place_with_keyboard(Page::Thread, place, MOTION);
        });
    }

    pub(crate) fn keyboard(&self) -> Keyboard {
        self.workspace
            .read_with(self.cx, |workspace, _| workspace.pages.keys.clone())
    }

    pub(crate) fn give_keyboard_to(
        &mut self,
        page: Option<Page>,
    ) {
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.give_keyboard_to(page, cx);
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

    pub(crate) fn cover(
        &mut self,
        page: Page,
        (shade, touches, side): Cover,
    ) {
        self.workspace.update(self.cx, |workspace, _| {
            workspace.darken(page, shade);
            workspace.set_touches(page, touches);
            workspace.lie_under_a_card(page, side);
        });
    }

    pub(crate) fn cover_of(
        &self,
        pane: &PaneId,
    ) -> Covered {
        let view = self.view_of(pane);
        let calls = self.doubles.mock.calls();
        let last = || calls.iter().rev();
        let shade = last().find_map(|call| match call {
            Call::Darken { id, amount } => (Some(*id) == view).then_some(*amount),
            _ => None,
        });
        let touches = last().find_map(|call| match call {
            Call::SetTouches { id, touches } => (Some(*id) == view).then_some(*touches),
            _ => None,
        });
        let side = last().find_map(|call| match call {
            Call::LieUnderACard { id, side } => (Some(*id) == view).then_some(*side),
            _ => None,
        });
        (shade, touches, side)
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

    pub(crate) fn show_dialog(
        &mut self,
        top: f32,
    ) -> PaneId {
        let page = ModalPage {
            extension: "git".to_owned(),
            modal: "discard".to_owned(),
            entry: "ui/discard.html".to_owned(),
            params: Vec::new(),
        };
        let page = VisiblePane::modal(page, webview::Bounds::default(), Corners::default());
        let page = page.expect("a page");
        let bounds = Bounds::new(point(px(0.0), px(top)), size(px(402.0), px(600.0)));
        self.workspace.update(self.cx, |desk, cx| {
            desk.show_dialog(page, cx);
            desk.place_dialog(Some(uncovered(bounds, bounds)), cx);
        });
        self.dialog().expect("a dialog")
    }

    pub(crate) fn dialog(&mut self) -> Option<PaneId> {
        self.workspace.read_with(self.cx, |desk, _| desk.dialog())
    }

    pub(crate) fn is_dialog_loading(&mut self) -> bool {
        self.workspace
            .read_with(self.cx, |desk, _| desk.is_dialog_loading())
    }

    pub(crate) fn close_dialog(&mut self) {
        self.workspace.update(self.cx, Workspace::close_dialog);
    }
}

use gpui::Context;
use panehost::{Keyboard, PaneDisplay, VisiblePane};
use protocol::{PaneId, ShellFrame};
use stageview::WebPlace;

use crate::workspace::Workspace;
use crate::workspace::pane::page::frame::placing::placed;
use webview::KeyboardMotion;

impl Workspace {
    pub fn show_dialog(
        &mut self,
        page: VisiblePane,
        cx: &mut Context<'_, Self>,
    ) {
        self.pages.dialog = Some((page, None));
        self.sync(cx);
    }

    pub fn place_dialog(
        &mut self,
        place: Option<WebPlace>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((_, held)) = &mut self.pages.dialog else {
            return;
        };
        if *held != place {
            *held = place;
            self.sync(cx);
        }
    }

    pub fn place_dialog_with_keyboard(
        &mut self,
        place: WebPlace,
        motion: KeyboardMotion,
    ) {
        if let Some((_, held)) = &mut self.pages.dialog {
            *held = Some(place);
        }
        self.move_with_keyboard(self.dialog_place(), motion);
    }

    pub fn close_dialog(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.pages.dialog.take().is_some() {
            self.pages.keys = Keyboard::Shell;
            self.sync(cx);
        }
    }

    #[must_use]
    pub fn dialog(&self) -> Option<PaneId> {
        let (page, _) = self.pages.dialog.as_ref()?;
        Some(page.pane.clone())
    }

    #[must_use]
    pub fn is_dialog_loading(&self) -> bool {
        let host = &self.pages.host;
        let is_web = |pane: &PaneId| host.display(pane) == PaneDisplay::Web;
        let shown = self.dialog().filter(is_web);
        shown.is_some_and(|pane| !host.is_mounted(&pane))
    }

    pub fn ask_the_dialog_to_close(&mut self) {
        if let Some(pane) = self.dialog() {
            self.tell_pages(|pages| pages.send(&pane, &ShellFrame::ModalDismissRequest));
        }
    }

    pub(super) fn dialog_place(&self) -> Option<VisiblePane> {
        let (page, place) = self.pages.dialog.as_ref()?;
        Some(placed(page.clone(), (*place)?))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::WishAnchor;

    use crate::test_support::screen::Screen;

    const TOUCHED: WishAnchor = WishAnchor {
        x: 10.0,
        y: 20.0,
        width: 30.0,
        height: 40.0,
    };

    #[gpui::test]
    fn a_dialog_loads_where_it_was_put_until_it_is_closed(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        assert!(!screen.is_dialog_loading());
        let dialog = screen.show_dialog(100.0);
        assert!(screen.is_dialog_loading());
        let frame = screen.frame_in(&dialog, TOUCHED);
        assert_eq!((frame.x, frame.y), (10.0, 120.0));
        screen.say_ready(&dialog);
        assert!(!screen.is_dialog_loading());
        screen.close_dialog();
        assert_eq!(screen.dialog(), None);
    }
}

use codeview::Workspace;
use gpui::{App, Bounds, Corners, Entity, Pixels};
use stageview::WebFrame;
use webview::{KeyboardMotion, Touches};

#[derive(Debug)]
pub(super) struct DialogFrame(pub(super) Entity<Workspace>);

impl WebFrame for DialogFrame {
    fn place(
        &self,
        place: (Bounds<Pixels>, Bounds<Pixels>),
        cx: &mut App,
    ) {
        self.0
            .update(cx, |desk, cx| desk.place_dialog(Some(place), cx));
    }

    fn place_with_keyboard(
        &self,
        place: (Bounds<Pixels>, Bounds<Pixels>),
        motion: KeyboardMotion,
        cx: &mut App,
    ) {
        self.0
            .update(cx, |desk, _| desk.place_dialog_with_keyboard(place, motion));
    }

    fn darken(
        &self,
        _: f32,
        _: &mut App,
    ) {
    }

    fn round(
        &self,
        _: Corners<Pixels>,
        _: &mut App,
    ) {
    }

    fn set_touches(
        &self,
        _: Touches,
        _: &mut App,
    ) {
    }

    fn hide(
        &self,
        cx: &mut App,
    ) {
        self.0.update(cx, |desk, cx| desk.place_dialog(None, cx));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::phone::shown::phone_view::dialog::test_support::asked;

    #[gpui::test]
    fn a_dialog_s_page_fills_what_its_header_leaves(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        let header = opened.part("dialog-cancel");
        let page = opened.web.place();
        let top = f64::from(f32::from(header.bottom()));
        assert!(page.y >= top, "{page:?}");
        let foot = opened
            .window
            .update(|window, _| window.viewport_size().height);
        assert!((page.y + page.height - f64::from(f32::from(foot))).abs() < 1.0);
    }
}

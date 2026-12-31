use gpui::{AnyView, App, Entity, Window};
use sheet::GlassButton;
use stageview::Cover;

use crate::phone::shown::phone_view::dialog::dialog_event::DialogEvent;
use crate::phone::shown::phone_view::dialog::dialog_view::DialogView;

pub(super) struct DialogCover(pub(super) Entity<DialogView>);

impl Cover for DialogCover {
    fn view(&self) -> AnyView {
        self.0.clone().into()
    }

    fn lets_through(
        &self,
        _: &App,
    ) -> bool {
        false
    }

    fn buttons(
        &self,
        window: &Window,
        cx: &App,
    ) -> Vec<GlassButton> {
        vec![self.0.read(cx).cancel(window, cx)]
    }

    fn leave(
        &self,
        cx: &mut App,
    ) {
        self.0.update(cx, |_, cx| cx.emit(DialogEvent::Cancelled));
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::shown::phone_view::dialog::test_support::asked;

    #[gpui::test]
    fn nothing_below_a_dialog_is_drawn(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        assert!(opened.window.debug_bounds("cover").is_some());
        assert!(opened.window.debug_bounds("page-threads").is_none());
        let shown: Vec<_> = opened.glass().into_iter().map(|one| one.face.id).collect();
        assert_eq!(shown, ["dialog-cancel"]);
        let (cancel, title) = (opened.part("dialog-cancel"), opened.part("dialog-title"));
        assert_eq!((cancel.left(), cancel.size.width), (px(12.0), px(44.0)));
        assert!(cancel.right() < title.left());
    }

    #[gpui::test]
    fn a_dialog_stands_between_the_sides(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        for (width, left, right) in [(466.0, 0.0, 84.0), (874.0, 59.0, 59.0)] {
            opened.stand_on((width, 678.0), (left, right));
            let ends = opened.ends();
            let is_inside =
                |(_, from, to): &(String, f32, f32)| *from >= left && *to <= width - right;
            assert!(ends.iter().all(is_inside), "{width}: {ends:?}");
            let page = opened.web.place();
            let inside = (f64::from(left), f64::from(width - left - right));
            assert_eq!((page.x, page.width), inside);
        }
    }
}

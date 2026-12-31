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
        vec![DialogView::cancel(window, cx)]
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
}

use gpui::{AnyView, App, Entity};
use stageview::Cover;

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
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::phone::shown::phone_view::dialog::test_support::asked;

    #[gpui::test]
    fn nothing_below_a_dialog_is_drawn(cx: &mut TestAppContext) {
        let mut opened = asked(cx);
        assert!(opened.window.debug_bounds("cover").is_some());
        assert!(opened.window.debug_bounds("page-threads").is_none());
    }
}

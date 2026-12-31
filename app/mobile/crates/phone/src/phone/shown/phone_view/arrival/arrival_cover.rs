use gpui::{AnyView, App, Entity, Window};
use sheet::GlassButton;
use stageview::Cover;

pub(super) struct ArrivalCover(pub(super) Entity<welcome::View>);

impl Cover for ArrivalCover {
    fn view(&self) -> AnyView {
        self.0.clone().into()
    }

    fn lets_through(
        &self,
        cx: &App,
    ) -> bool {
        self.0.read(cx).lets_through(cx)
    }

    fn buttons(
        &self,
        window: &Window,
        cx: &App,
    ) -> Vec<GlassButton> {
        self.0.read(cx).buttons(window, cx)
    }

    fn leave(
        &self,
        cx: &mut App,
    ) {
        self.0.update(cx, welcome::View::go_back);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

    #[gpui::test]
    fn what_was_there_shows_again_while_the_pages_leave(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.open_the_hosts();
        opened.press_part("rail-add-host");
        assert!(opened.window.debug_bounds("rail").is_none());
        opened.touch_part("back");
        for selector in ["cover", "rail"] {
            let shown = opened.window.debug_bounds(selector);
            assert!(shown.is_some(), "{selector} is hidden");
        }
    }
}

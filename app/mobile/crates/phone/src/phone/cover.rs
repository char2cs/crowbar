use gpui::{
    Context, InteractiveElement as _, IntoElement, ParentElement as _, Pixels, Render, Styled as _,
    Subscription, Window, div, px,
};
use ui::{Surface, Theme, Wordmark};

use crate::phone::boot::look;

const MARK_WIDTH: Pixels = px(220.0);

#[derive(Debug)]
pub struct Cover {
    _system: Subscription,
}

impl Cover {
    #[must_use]
    pub fn new(window: &Window) -> Self {
        Self {
            _system: look::follow_the_system(window),
        }
    }
}

impl Render for Cover {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let mark = Wordmark::new(MARK_WIDTH).color(palette.foreground());
        div()
            .size_full()
            .flex()
            .items_center()
            .justify_center()
            .bg(palette.background())
            .child(div().debug_selector(|| "word-mark".into()).child(mark))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px, size};

    use super::*;

    #[gpui::test]
    fn the_word_mark_stands_in_the_middle(cx: &mut TestAppContext) {
        cx.update(|cx| look::dress(cx).expect("the design system installs"));
        let (_, cx) = cx.add_window_view(|window, _| Cover::new(window));
        cx.simulate_resize(size(px(402.0), px(874.0)));
        cx.run_until_parked();
        let mark = cx.debug_bounds("word-mark").expect("the word mark");
        assert_eq!(mark.size.width, MARK_WIDTH);
        assert_eq!(mark.center(), point(px(201.0), px(437.0)));
    }
}

use gpui::{
    AnyElement, App, Div, FontWeight, InteractiveElement as _, IntoElement as _,
    ParentElement as _, Pixels, SharedString, Stateful, Styled as _, Window, div, px,
};
use ui::{
    ClickTarget as _, PartRole, ReadPart, Readable as _, Surface, Theme, text_size, touch_wash,
};

pub(crate) const PICTURE: f32 = 20.0;
const HEIGHT: f32 = 48.0;
const GAP: f32 = 12.0;
const TEXT: f32 = 16.0;
const HEADING: f32 = 14.0;
const LINE_OF_TEXT: f32 = 1.618;
const CORNERS: f32 = 12.0;
const ABOVE: f32 = 16.0;
const INSET: f32 = 12.0;

pub(crate) struct Line {
    pub(crate) id: SharedString,
    pub(crate) label: SharedString,
    pub(crate) picture: AnyElement,
}

impl Line {
    pub(crate) fn draw(
        self,
        window: &Window,
        cx: &App,
    ) -> Stateful<Div> {
        let Self { id, label, picture } = self;
        let palette = Theme::of(window, cx).palette(Surface::Window);
        div()
            .id(id.clone())
            .relative()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .min_h(px(HEIGHT))
            .px(px(INSET))
            .rounded(px(CORNERS))
            .text_size(text_size::of(TEXT))
            .text_color(palette.foreground())
            .click_target()
            .child(touch_wash(palette.accent(), px(CORNERS)))
            .child(picture)
            .child(div().flex_1().min_w_0().truncate().child(label.clone()))
            .readable(ReadPart::button(id, label))
    }
}

pub(crate) fn tall_enough(
    (least, text): (f32, f32),
    window: &Window,
) -> Pixels {
    let line = text_size::of(text).to_pixels(window.rem_size()) * LINE_OF_TEXT;
    line.max(px(least))
}

pub(crate) fn heading(
    text: SharedString,
    window: &Window,
    cx: &App,
) -> AnyElement {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    div()
        .relative()
        .mt(px(ABOVE))
        .mx(px(INSET))
        .text_size(text_size::of(HEADING))
        .font_weight(FontWeight::MEDIUM)
        .text_color(palette.muted_foreground())
        .child(text.clone())
        .readable(ReadPart::new(
            format!("heading {text}"),
            text,
            PartRole::Heading,
        ))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_row_is_high_enough_for_a_finger(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let row = screen.frame_of("open terminal");
        assert!(row.height >= 44.0, "{row:?}");
        assert!(row.width > 300.0, "as wide as the page: {row:?}");
    }

    #[gpui::test]
    fn a_row_grows_with_the_text(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for (scale, height) in [(1.0, 48.0), (3.0, 78.0)] {
            screen.scale_text(scale);
            let row = screen.frame_of("open terminal");
            assert!((row.height - height).abs() < 1.0, "at {scale}: {row:?}");
        }
    }
}

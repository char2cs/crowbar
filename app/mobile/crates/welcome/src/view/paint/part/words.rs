use gpui::{Div, Hsla, IntoElement, ParentElement as _, Styled as _, StyledText, div, px};
use ui::TrackedText;

use crate::view::paint::look::Look;

const TRACKING: f32 = -0.01;
const NOTE: (f32, f32) = (17.0, 25.0);

pub(crate) fn titled(
    text: &str,
    (size, line): (f32, f32),
    look: &Look,
) -> Div {
    let words = text.split_inclusive(' ').map(str::to_owned);
    div()
        .relative()
        .flex()
        .flex_wrap()
        .font_family(look.heading)
        .text_size(px(size))
        .line_height(px(line))
        .children(words.map(|word| TrackedText::new(word, TRACKING)))
}

pub(crate) fn note(
    text: impl IntoElement,
    color: Hsla,
    look: &Look,
) -> Div {
    let (size, line) = NOTE;
    div()
        .relative()
        .text_size(px(size * look.scale))
        .line_height(px(line * look.scale))
        .text_color(color)
        .child(text)
}

pub(crate) fn with_command(
    (before, command, after): (&str, &str, &str),
    look: &Look,
) -> StyledText {
    let mut plain = gpui::TextStyle {
        color: look.quiet,
        font_family: look.text.into(),
        ..gpui::TextStyle::default()
    };
    let (first, last) = (plain.to_run(before.len()), plain.to_run(after.len()));
    plain.font_family = look.mono.into();
    let middle = plain.to_run(command.len());
    let whole = [before, command, after].concat();
    StyledText::new(whole).with_runs(vec![first, middle, last])
}

#[cfg(test)]
mod tests {
    use gpui::{InteractiveElement as _, TestAppContext, point, size};
    use gradient::SpaceTheme;
    use ui::Theme;

    use super::*;

    #[gpui::test]
    fn a_long_title_goes_on_in_the_next_line(cx: &mut TestAppContext) {
        const WIDTHS: [f32; 2] = [900.0, 180.0];
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let cx = cx.add_empty_window();
        let look = Look::of(Theme::default(), &SpaceTheme::default());
        let heights = WIDTHS.map(|width| {
            let title = titled("The camera is off", (38.0, 42.0), &look);
            let drawn = title.debug_selector(|| "title".to_owned());
            let whole = div().w(px(width)).child(drawn);
            let room = size(px(width), px(900.0));
            cx.draw(point(px(0.0), px(0.0)), room, |_, _| whole);
            let bounds = cx.debug_bounds("title");
            f32::from(bounds.expect("it is drawn").size.height)
        });
        let [one, more] = heights;
        assert!((one - 42.0).abs() < 0.01, "{one}");
        assert!(more >= 84.0, "{more}");
    }
}

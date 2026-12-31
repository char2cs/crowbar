use std::time::Instant;

use gpui::{Div, InteractiveElement, ParentElement, Rems, Styled, div, rems};
use slotview::{Segment, Subtitle};
use ui::{Motion, Palette, Rotation};

use crate::sidebar::SPACE_XS;
use ideshell::tone_color;

pub(crate) fn subtitle_view(
    subtitle: &Subtitle,
    timing: (Rotation, Instant, Motion),
    look: (&Palette, &'static str, Rems),
) -> Div {
    let (rotation, now, motion) = timing;
    let (palette, mono, height) = look;
    let count = subtitle.len();
    let current = rotation.index(now, count);
    let leaving = rotation.previous(now, count, motion);
    let progress = rotation.progress(now, count, motion);
    let frame = div().relative().overflow_hidden().h(height).w_full();
    let arriving = subtitle
        .line(current)
        .map(|segments| slid(segments, (palette, mono), rems(height.0 * (1.0 - progress))));
    let departing = leaving
        .and_then(|index| subtitle.line(index))
        .map(|segments| slid(segments, (palette, mono), rems(-height.0 * progress)));
    frame.children(departing).children(arriving)
}

fn slid(
    segments: &[Segment],
    (palette, mono): (&Palette, &'static str),
    offset: Rems,
) -> Div {
    let texts = segments
        .iter()
        .map(|segment| text_of(segment, palette, mono));
    div()
        .absolute()
        .top(offset)
        .left_0()
        .flex()
        .items_center()
        .gap(SPACE_XS)
        .children(texts)
}

fn text_of(
    segment: &Segment,
    palette: &Palette,
    mono: &'static str,
) -> Div {
    let selector = format!("subtitle-segment-{}", segment.text);
    let text = div()
        .debug_selector(move || selector)
        .text_color(tone_color(segment.tone, palette))
        .child(segment.text.clone());
    if segment.mono {
        return text.font_family(mono);
    }
    text
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use slotview::{Item, Tone};
    use ui::{Surface, Theme, text_size};

    use super::*;
    use crate::test_support::{measure, mount};

    fn segment(text: &str) -> Segment {
        Segment {
            text: text.to_owned(),
            tone: Tone::Muted,
            mono: false,
        }
    }

    fn line(text: &str) -> Item {
        Item::Subtitle {
            segments: vec![segment(text)],
            priority: 0,
        }
    }

    fn height_of(
        cx: &mut TestAppContext,
        items: &[Item],
    ) -> f32 {
        let subtitle = Subtitle::from_items(items);
        let bounds = measure(cx, move |window, cx| {
            let palette = Theme::of(window, cx).palette(Surface::Chrome);
            let timing = (
                Rotation::new(Instant::now()),
                Instant::now(),
                Motion::of(cx),
            );
            subtitle_view(&subtitle, timing, (&palette, "mono", text_size::of(14.0)))
        });
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn the_frame_is_one_line_tall_however_many_lines_rotate(cx: &mut TestAppContext) {
        assert_eq!(height_of(cx, &[line("a")]), 14.0, "one line");
        assert_eq!(height_of(cx, &[line("a"), line("b")]), 14.0, "two");
    }

    #[gpui::test]
    fn segments_of_a_line_stand_apart(cx: &mut TestAppContext) {
        let subtitle = Subtitle::from_items(&[Item::Subtitle {
            segments: vec![segment("chat"), segment("+3")],
            priority: 0,
        }]);
        let cx = mount(cx, move |window, cx| {
            let palette = Theme::of(window, cx).palette(Surface::Chrome);
            let now = Instant::now();
            let timing = (Rotation::new(now), now, Motion::of(cx));
            subtitle_view(&subtitle, timing, (&palette, "mono", text_size::of(14.0)))
        });
        let first = cx.debug_bounds("subtitle-segment-chat").unwrap();
        let next = cx.debug_bounds("subtitle-segment-+3").unwrap();
        assert_eq!(next.left() - first.right(), SPACE_XS);
    }
}

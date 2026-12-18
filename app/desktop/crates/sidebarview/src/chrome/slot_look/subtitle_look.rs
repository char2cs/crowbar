use std::time::Instant;

use gpui::{Div, ParentElement, Pixels, Styled, div};
use slotview::{Segment, Subtitle};
use ui::{Motion, Palette};

use super::{Rotation, tone_color};

pub(crate) fn subtitle_view(
    subtitle: &Subtitle,
    timing: (Rotation, Instant, Motion),
    look: (&Palette, &'static str, Pixels),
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
        .map(|segments| slid(segments, (palette, mono), height * (1.0 - progress)));
    let departing = leaving
        .and_then(|index| subtitle.line(index))
        .map(|segments| slid(segments, (palette, mono), -height * progress));
    frame.children(departing).children(arriving)
}

fn slid(
    segments: &[Segment],
    (palette, mono): (&Palette, &'static str),
    offset: Pixels,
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
        .children(texts)
}

fn text_of(
    segment: &Segment,
    palette: &Palette,
    mono: &'static str,
) -> Div {
    let text = div()
        .text_color(tone_color(segment.tone, palette))
        .child(segment.text.clone());
    if segment.mono {
        return text.font_family(mono);
    }
    text
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use slotview::{Item, Tone};
    use ui::{Surface, Theme};

    use super::*;
    use crate::test_support::measure;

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
        let bounds = measure(cx, move |_, cx| {
            let palette = Theme::of(cx).palette(Surface::Chrome);
            let timing = (
                Rotation::new(Instant::now()),
                Instant::now(),
                Motion::of(cx),
            );
            subtitle_view(&subtitle, timing, (&palette, "mono", px(14.0)))
        });
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn the_frame_is_one_line_tall_however_many_lines_rotate(cx: &mut TestAppContext) {
        assert_eq!(height_of(cx, &[line("a")]), 14.0, "one line");
        assert_eq!(height_of(cx, &[line("a"), line("b")]), 14.0, "two");
    }
}

pub(in crate::panels::chats::row_elements) mod look;
pub(in crate::panels::chats::row_elements) mod row_input;
pub(in crate::panels::chats::row_elements) mod trailing;

use gpui::prelude::FluentBuilder;
use gpui::{Div, FontWeight, InteractiveElement, ParentElement, Styled, div, px};
use sidebar::{Row, Titling};
use ui::Palette;
use ui::text_size;

use crate::chrome::subtitle_view;
use crate::panels::chats::row_elements::face::row_label::look::{Look, Timing};
use crate::panels::chats::row_elements::face::row_label::row_input::RowInput;
use crate::sidebar::SPACE_XS;
use ideshell::tone_color;

const TITLE_SIZE: f32 = 13.0;
const SUBLABEL_SIZE: f32 = 10.5;
const SUBLABEL_LINE: f32 = 13.0;
const TITLE_NUDGE: f32 = 1.0;

pub(crate) fn label(
    row: &Row,
    input: Option<&RowInput>,
    look: &Look<'_>,
) -> Div {
    let (mono, palette, rotation) = (look.mono, look.palette, look.timing);
    let column = div()
        .debug_selector(|| "row-label".into())
        .flex()
        .flex_col()
        .flex_1()
        .min_w_0()
        .justify_center()
        .overflow_hidden();
    if let Some(input) = input {
        return column.child(input_view(input, (mono, palette)));
    }
    let title = title(row);
    if let Some(waits) = row.waiting_move() {
        let line = second_line(palette).truncate().child(waits);
        return column.child(title).child(line);
    }
    if !row.subtitle.is_empty() {
        return column
            .child(title)
            .child(subtitle(row, rotation, (mono, palette)));
    }
    column.child(title)
}

pub(crate) fn input_view(
    input: &RowInput,
    (mono, palette): (&'static str, &Palette),
) -> Div {
    let line = div().flex().min_w_0().child(input.field.clone());
    match &input.error {
        Some(reason) => div()
            .flex()
            .flex_col()
            .child(line)
            .child(error_line(reason, mono, palette)),
        None => line,
    }
}

fn error_line(
    reason: &str,
    mono: &'static str,
    palette: &Palette,
) -> Div {
    div()
        .truncate()
        .font_family(mono)
        .font_weight(FontWeight::NORMAL)
        .text_size(text_size::of(SUBLABEL_SIZE))
        .line_height(text_size::of(SUBLABEL_LINE))
        .text_color(palette.destructive())
        .child(reason.to_owned())
}

fn title(row: &Row) -> Div {
    let title = div()
        .truncate()
        .text_size(text_size::of(TITLE_SIZE))
        .font_weight(FontWeight::MEDIUM)
        .relative()
        .top(px(TITLE_NUDGE))
        .child(row.label.clone());
    title.when(row.titling == Titling::Provisional, Styled::italic)
}

fn subtitle(
    row: &Row,
    rotation: Option<Timing>,
    (mono, palette): (&'static str, &Palette),
) -> Div {
    let line = second_line(palette);
    let Some(timing) = rotation else {
        return line.truncate().child(static_line(row, mono, palette));
    };
    line.child(subtitle_view(
        &row.subtitle,
        timing,
        (palette, mono, text_size::of(SUBLABEL_LINE)),
    ))
}

fn second_line(palette: &Palette) -> Div {
    div()
        .text_size(text_size::of(SUBLABEL_SIZE))
        .line_height(text_size::of(SUBLABEL_LINE))
        .text_color(palette.muted_foreground())
}

fn static_line(
    row: &Row,
    mono: &'static str,
    palette: &Palette,
) -> Div {
    let segments = row.subtitle.line(0).unwrap_or_default();
    let texts = segments.iter().map(|segment| {
        let text = div()
            .text_color(tone_color(segment.tone, palette))
            .child(segment.text.clone());
        text.when(segment.mono, |text| text.font_family(mono))
    });
    div().flex().gap(SPACE_XS).children(texts)
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use gpui::{App, TestAppContext};
    use ui::{Motion, Rotation, Surface, Theme};

    use super::*;
    use slotview::{Item, Segment, Subtitle, Tone};

    use crate::test_support::{chat, measure};

    fn height(
        cx: &mut TestAppContext,
        row: Row,
    ) -> f32 {
        let bounds = measure(cx, move |window, cx| {
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            label(
                &row,
                None,
                &Look::new(Theme::of(window, cx).mono_family(), palette, None),
            )
        });
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn a_row_with_a_subtitle_shows_a_second_line(cx: &mut TestAppContext) {
        let plain = height(cx, chat("Refactor"));
        let mut described = chat("Refactor");
        described.subtitle = Subtitle::from_items(&[feature_line()]);
        let two_lines = height(cx, described);
        assert!(two_lines > plain);
        let mut waits = chat("Refactor");
        waits.pending_move = Some("feat".into());
        assert_eq!(height(cx, waits), two_lines, "it says where it goes");
    }

    type Timed = fn(&App) -> Timing;

    fn turning(cx: &App) -> Timing {
        let now = Instant::now();
        (Rotation::new(now), now, Motion::of(cx))
    }

    fn height_at_a_large_size(
        cx: &mut TestAppContext,
        timed: Option<Timed>,
    ) -> f32 {
        let mut row = chat("Refactor");
        row.subtitle = Subtitle::from_items(&[feature_line(), feature_line()]);
        let bounds = measure(cx, move |window, cx| {
            window.set_rem_size(px(25.6));
            let palette = &Theme::of(window, cx).palette(Surface::Chrome);
            let timing = timed.map(|timed| timed(cx));
            label(
                &row,
                None,
                &Look::new(Theme::of(window, cx).mono_family(), palette, timing),
            )
        });
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn a_rotating_second_line_is_as_high_as_a_still_one_at_a_large_size(cx: &mut TestAppContext) {
        let still = height_at_a_large_size(cx, None);
        assert_eq!(height_at_a_large_size(cx, Some(turning)), still);
    }

    fn feature_line() -> Item {
        let segment = Segment {
            text: "feat".into(),
            tone: Tone::Muted,
            mono: true,
        };
        Item::Subtitle {
            segments: vec![segment],
            priority: 0,
        }
    }
}

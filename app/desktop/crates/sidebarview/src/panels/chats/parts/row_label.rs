pub(super) mod look;
pub(super) mod row_input;
pub(super) mod trailing;

use gpui::prelude::FluentBuilder;
use gpui::{Div, FontWeight, InteractiveElement, ParentElement, Styled, div, px};
use sidebar::{Row, RowKind, Titling};
use slotview::Tone;
use ui::Palette;

use crate::panels::chats::parts::row_label::look::{Look, Timing};
use crate::panels::chats::parts::row_label::row_input::RowInput;
use crate::sidebar::{SPACE_XS, TEXT_SMALL};
use crate::slot_look::{subtitle_view, tone_color};

const TITLE_SIZE: f32 = 13.0;
const SUBLABEL_SIZE: f32 = 10.5;
const SUBLABEL_LINE: f32 = 13.0;
const TITLE_NUDGE: f32 = 1.0;
const SUBLABEL_NUDGE: f32 = -0.5;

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
    let title = title(row, mono);
    if !row.subtitle.is_empty() {
        return column
            .child(title)
            .child(subtitle(row, rotation, (mono, palette)));
    }
    if !row.is_two_line() {
        return column.child(title);
    }
    column.child(title).child(sublabel(row, mono, palette))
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
        .text_size(px(SUBLABEL_SIZE))
        .line_height(px(SUBLABEL_LINE))
        .text_color(palette.destructive())
        .child(reason.to_owned())
}

fn title(
    row: &Row,
    mono: &'static str,
) -> Div {
    let title = div()
        .truncate()
        .text_size(px(TITLE_SIZE))
        .font_weight(FontWeight::MEDIUM)
        .relative()
        .top(px(TITLE_NUDGE))
        .child(row.label.clone());
    let title = title.when(row.titling == Titling::Provisional, Styled::italic);
    let monospaced =
        row.kind == RowKind::RepoHeader || (row.kind == RowKind::Branch && !row.is_two_line());
    if monospaced {
        return title.font_family(mono).text_size(TEXT_SMALL);
    }
    title
}

fn subtitle(
    row: &Row,
    rotation: Option<Timing>,
    (mono, palette): (&'static str, &Palette),
) -> Div {
    let line = div()
        .text_size(px(SUBLABEL_SIZE))
        .line_height(px(SUBLABEL_LINE))
        .text_color(palette.muted_foreground());
    let Some(timing) = rotation else {
        return line.truncate().child(static_line(row, mono, palette));
    };
    line.child(subtitle_view(
        &row.subtitle,
        timing,
        (palette, mono, px(SUBLABEL_LINE)),
    ))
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

fn sublabel(
    row: &Row,
    mono: &'static str,
    palette: &Palette,
) -> Div {
    let counts = row.workspace.iter().flat_map(|workspace| {
        [
            (workspace.added, '+', tone_color(Tone::Positive, palette)),
            (workspace.deleted, '-', tone_color(Tone::Negative, palette)),
        ]
    });
    let branch = row
        .workspace
        .as_ref()
        .map_or_default(|workspace| workspace.branch.clone());
    let line = div()
        .flex()
        .gap(SPACE_XS)
        .truncate()
        .font_family(mono)
        .font_weight(FontWeight::NORMAL)
        .text_size(px(SUBLABEL_SIZE))
        .line_height(px(SUBLABEL_LINE))
        .relative()
        .top(px(SUBLABEL_NUDGE))
        .text_color(palette.muted_foreground())
        .child(div().min_w_0().truncate().child(branch));
    counts
        .filter(|(count, ..)| *count > 0)
        .fold(line, |line, (count, sign, color)| {
            line.child(div().text_color(color).child(format!("{sign}{count}")))
        })
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::{Surface, Theme};

    use super::*;
    use sidebar::{Workspace, WorkspaceStatus};

    use crate::test_support::{chat, measure, mount};

    fn height(
        cx: &mut TestAppContext,
        row: Row,
    ) -> f32 {
        let bounds = measure(cx, move |_, cx| {
            let palette = &Theme::of(cx).palette(Surface::Chrome);
            label(
                &row,
                None,
                &Look::new(Theme::of(cx).mono_family(), palette, None),
            )
        });
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn a_row_with_a_workspace_shows_a_second_line(cx: &mut TestAppContext) {
        let plain = height(cx, chat("Refactor"));
        let mut two = Row::new("b", RowKind::Branch, 1, "Branch");
        two.workspace = Some(Workspace {
            status: WorkspaceStatus::New,
            branch: "feature".into(),
            added: 1,
            deleted: 0,
            held_by_path: None,
        });
        assert!(height(cx, two) > plain);
    }

    #[gpui::test]
    fn a_title_too_long_for_its_row_ends_in_an_ellipsis(cx: &mut TestAppContext) {
        let laid = std::rc::Rc::new(std::cell::RefCell::new(gpui::TextLayout::default()));
        let seen = std::rc::Rc::clone(&laid);
        mount(cx, move |_, _| {
            let text = gpui::StyledText::new("Perf fixture: a chat title far too long for the row");
            seen.replace(text.layout().clone());
            let title = div().truncate().text_size(px(TITLE_SIZE)).child(text);
            div()
                .flex()
                .w(px(120.0))
                .child(div().flex().flex_col().flex_1().min_w_0().child(title))
        });
        let text = laid.borrow().text();
        assert!(text.ends_with('…'), "{text}");
    }

    #[gpui::test]
    fn a_branch_line_too_long_for_its_row_ends_in_an_ellipsis(cx: &mut TestAppContext) {
        let laid = std::rc::Rc::new(std::cell::RefCell::new(gpui::TextLayout::default()));
        let seen = std::rc::Rc::clone(&laid);
        mount(cx, move |_, _| {
            let text = gpui::StyledText::new("feature/pricing-rounding-and-more");
            seen.replace(text.layout().clone());
            let line = div()
                .flex()
                .gap(SPACE_XS)
                .truncate()
                .text_size(px(SUBLABEL_SIZE))
                .child(div().min_w_0().truncate().child(text));
            let line = line.relative().top(px(SUBLABEL_NUDGE)).font_family("Lilex");
            let column = div()
                .flex()
                .flex_col()
                .flex_1()
                .min_w_0()
                .justify_center()
                .overflow_hidden()
                .child(div().truncate().child("Untitled chat"))
                .child(line);
            div()
                .flex()
                .items_center()
                .w(px(140.0))
                .child(div().flex_none().size(px(16.0)))
                .child(column)
                .child(div().flex_none().w(px(50.0)))
        });
        let text = laid.borrow().text();
        assert!(text.ends_with('…'), "{text}");
    }
}

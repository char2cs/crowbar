use gpui::prelude::FluentBuilder as _;
use gpui::{
    Div, FontWeight, InteractiveElement as _, IntoElement, ParentElement as _, Pixels, Styled as _,
    div, px,
};
use settings::{Line, Record};
use ui::text_size;
use ui::{ScaledText, Surface, Theme};

use crate::frame::spacing;
use crate::screen::pages::records::look::{tone_ink, written};
use crate::screen::pages::tag::tag;

const TITLE: gpui::Rems = text_size::of(13.0);
const TITLE_LINE: gpui::Rems = text_size::of(18.0);
const LINE_LEADING: f32 = 1.45;
const LINE_TOP: Pixels = px(2.0);

pub(crate) fn record_text(
    source: &str,
    record: &Record,
    theme: &Theme,
) -> impl IntoElement + use<> {
    let lines: Vec<Div> = record
        .lines()
        .iter()
        .enumerate()
        .map(|(index, line)| {
            let selector = format!("record-line-{source}-{}-{index}", record.id());
            line_text(line, theme).debug_selector(move || selector)
        })
        .collect();
    div()
        .flex()
        .flex_col()
        .flex_1()
        .min_w_0()
        .child(title_line(source, record, theme))
        .children(lines)
}

fn title_line(
    source: &str,
    record: &Record,
    theme: &Theme,
) -> Div {
    let selector = format!("record-title-{source}-{}", record.id());
    let tags: Vec<Div> = record
        .tags()
        .iter()
        .map(|text| tag((record.id(), text.clone()), theme))
        .collect();
    div()
        .flex()
        .flex_wrap()
        .items_center()
        .gap(spacing::COMFORTABLE)
        .min_w_0()
        .child(
            div()
                .debug_selector(move || selector)
                .min_w_0()
                .truncate()
                .text_size(TITLE)
                .line_height(TITLE_LINE)
                .font_weight(FontWeight::MEDIUM)
                .text_color(theme.palette(Surface::Window).foreground())
                .child(record.title().to_owned()),
        )
        .children(tags)
}

fn line_family(
    line: &Line,
    theme: &Theme,
) -> &'static str {
    if line.is_mono() {
        return theme.mono_family();
    }
    theme.ui_family()
}

fn line_text(
    line: &Line,
    theme: &Theme,
) -> Div {
    div()
        .mt(LINE_TOP)
        .font_family(line_family(line, theme))
        .text_size(ScaledText::Sm.size(theme))
        .line_height(gpui::relative(LINE_LEADING))
        .text_color(tone_ink(line.tone(), theme))
        .when(!line.is_wrapping(), gpui::Styled::truncate)
        .child(written(line, theme))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::measure;

    fn height(
        cx: &mut TestAppContext,
        record: Record,
    ) -> f32 {
        let bounds = measure(cx, move |window, cx| {
            let text = record_text("list", &record, &Theme::of(window, cx));
            div().w(px(160.0)).child(text)
        });
        f32::from(bounds.size.height)
    }

    #[gpui::test]
    fn a_line_takes_a_second_row_only_when_it_wraps(cx: &mut TestAppContext) {
        const WORDS: &str = "Branches, worktrees and branch review for your threads.";
        let bare = height(cx, Record::new("git", "Git"));
        let cut = height(cx, Record::new("git", "Git").line(Line::plain(WORDS)));
        let wrapped = height(
            cx,
            Record::new("git", "Git").line(Line::plain(WORDS).wrapping()),
        );
        assert!(bare < cut && cut < wrapped, "{bare} {cut} {wrapped}");
    }
}

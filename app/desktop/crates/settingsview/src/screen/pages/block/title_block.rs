pub(super) mod title_control;

use gpui::{
    AnyElement, App, Div, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, Window,
    div, px,
};
use settings::{Page, PageGroup};
use ui::text_size;
use ui::{ScaledText, Surface, Theme};

const TITLE: gpui::Rems = text_size::of(30.0);
const TITLE_LINE: gpui::Rems = text_size::of(36.0);
const TITLE_TOP: Pixels = px(4.0);
const TITLE_FOOT: Pixels = px(12.0);
const TITLE_GAP: Pixels = px(12.0);
const TITLE_BASIS: Pixels = px(120.0);
const NOTE: f32 = 12.5;
const NOTE_LINE: gpui::Rems = text_size::of(18.0);
const WHERE_PULL: Pixels = px(-8.0);
const WHERE_FOOT: Pixels = px(14.0);
const NOTE_PULL: Pixels = px(-4.0);
pub(in crate::screen::pages) const NOTE_FOOT: Pixels = px(10.0);
const SECTION: gpui::Rems = text_size::of(18.0);
const SECTION_LINE: gpui::Rems = text_size::of(24.0);
const SECTION_TOP: Pixels = px(22.0);
const SECTION_FOOT: Pixels = px(4.0);

pub(in crate::screen::pages) fn page_title(
    title: &str,
    control: Option<AnyElement>,
    window: &Window,
    cx: &App,
) -> Div {
    let theme = Theme::of(window, cx);
    let held = control.map(|control| {
        div()
            .debug_selector(|| "page-control".to_owned())
            .max_w_full()
            .min_w_0()
            .child(control)
    });
    let words = div()
        .debug_selector(|| "page-title".to_owned())
        .flex_grow(1.0)
        .flex_shrink(1.0)
        .flex_basis(TITLE_BASIS)
        .min_w_0()
        .truncate()
        .child(title.to_owned());
    div()
        .flex()
        .flex_wrap()
        .items_center()
        .gap(TITLE_GAP)
        .mt(TITLE_TOP)
        .mb(TITLE_FOOT)
        .font_family(theme.heading_family())
        .text_size(TITLE)
        .line_height(TITLE_LINE)
        .text_color(theme.palette(Surface::Window).foreground())
        .child(words)
        .children(held)
}

pub(in crate::screen::pages) fn where_note(
    text: &str,
    window: &Window,
    cx: &App,
) -> Div {
    note(text, window, cx).mt(WHERE_PULL).mb(WHERE_FOOT)
}

pub(in crate::screen::pages) fn page_note(
    text: &str,
    window: &Window,
    cx: &App,
) -> Div {
    note(text, window, cx).mt(NOTE_PULL).mb(NOTE_FOOT)
}

fn note(
    text: &str,
    window: &Window,
    cx: &App,
) -> Div {
    let theme = Theme::of(window, cx);
    div()
        .font_family(theme.ui_family())
        .text_size(px(NOTE * theme.ui_scale()))
        .line_height(NOTE_LINE)
        .text_color(theme.palette(Surface::Window).muted_foreground())
        .child(text.to_owned())
}

pub(in crate::screen::pages) fn section_title(
    title: &str,
    description: Option<&str>,
    window: &Window,
    cx: &App,
) -> Div {
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let note = description.map(|text| {
        div()
            .font_family(theme.ui_family())
            .text_size(ScaledText::Sm.size(&theme))
            .text_color(palette.muted_foreground())
            .child(text.to_owned())
    });
    let selector = format!("section-title-{title}");
    div()
        .debug_selector(move || selector)
        .mt(SECTION_TOP)
        .mb(SECTION_FOOT)
        .child(
            div()
                .font_family(theme.heading_family())
                .text_size(SECTION)
                .line_height(SECTION_LINE)
                .truncate()
                .text_color(palette.foreground())
                .child(title.to_owned()),
        )
        .children(note)
}

pub(in crate::screen::pages) fn where_line(
    page: &Page,
    host: Option<&str>,
) -> Option<String> {
    let engine = page.group() == PageGroup::Engine;
    host.filter(|_| engine)
        .map(|host| format!("Engine \u{b7} {host}"))
}

#[cfg(test)]
mod tests {
    use gpui::{IntoElement as _, TestAppContext};
    use settings::default_schema;

    use super::*;
    use crate::test_support::measure;

    #[test]
    fn a_page_says_whose_settings_it_holds() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("general", None),
            ("keybindings", None),
            ("hosts", None),
            ("providers", Some("Engine \u{b7} box")),
            ("extensions", None),
        ];
        let schema = default_schema().unwrap();
        for &(id, line) in CASES {
            let page = schema.pages().iter().find(|page| page.id().as_str() == id);
            let said = page.and_then(|page| where_line(page, Some("box")));
            assert_eq!(said.as_deref(), line, "{id}");
        }
    }

    #[gpui::test]
    fn a_section_title_is_a_24_pixel_line_between_22_and_4(cx: &mut TestAppContext) {
        let bounds = measure(cx, |window, cx| {
            section_title("Icons", None, window, cx).into_any_element()
        });
        assert_eq!(f32::from(bounds.size.height), 22.0 + 24.0 + 4.0);
    }
}

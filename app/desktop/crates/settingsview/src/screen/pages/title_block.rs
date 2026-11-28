use gpui::{App, Div, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, div, px};
use settings::{Page, PageGroup};
use ui::{ScaledText, Surface, Theme};

const TITLE: Pixels = px(30.0);
const TITLE_LINE: Pixels = px(36.0);
const TITLE_TOP: Pixels = px(4.0);
const TITLE_FOOT: Pixels = px(12.0);
const NOTE: f32 = 12.5;
const NOTE_PULL: Pixels = px(-8.0);
pub(super) const NOTE_FOOT: Pixels = px(14.0);
const SECTION: Pixels = px(18.0);
const SECTION_LINE: Pixels = px(24.0);
const SECTION_TOP: Pixels = px(22.0);
const SECTION_FOOT: Pixels = px(4.0);

pub(super) fn page_title(
    title: &str,
    cx: &App,
) -> Div {
    let theme = Theme::of(cx);
    div()
        .debug_selector(|| "page-title".to_owned())
        .mt(TITLE_TOP)
        .mb(TITLE_FOOT)
        .font_family(theme.heading_family())
        .text_size(TITLE)
        .line_height(TITLE_LINE)
        .text_color(theme.palette(Surface::Window).foreground())
        .child(title.to_owned())
}

pub(super) fn page_note(
    text: &str,
    cx: &App,
) -> Div {
    let theme = Theme::of(cx);
    div()
        .mt(NOTE_PULL)
        .mb(NOTE_FOOT)
        .font_family(theme.ui_family())
        .text_size(px(NOTE * theme.ui_scale()))
        .text_color(theme.palette(Surface::Window).muted_foreground())
        .child(text.to_owned())
}

pub(super) fn section_title(
    title: &str,
    description: Option<&str>,
    cx: &App,
) -> Div {
    let theme = Theme::of(cx);
    let palette = theme.palette(Surface::Window);
    let note = description.map(|text| {
        div()
            .font_family(theme.ui_family())
            .text_size(ScaledText::Sm.size(theme))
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
                .text_color(palette.foreground())
                .child(title.to_owned()),
        )
        .children(note)
}

pub(super) fn where_line(
    page: &Page,
    host: Option<&str>,
) -> Option<String> {
    match page.group() {
        PageGroup::Client => Some(client_line(page.id().as_str()).to_owned()),
        PageGroup::Engine => host.map(|host| format!("Engine \u{b7} {host}")),
        PageGroup::Extensions => None,
    }
}

fn client_line(page: &str) -> &'static str {
    match page {
        "keybindings" => "This app \u{b7} includes commands added by extensions",
        "hosts" => "This app \u{b7} the machines it connects to",
        _ => "This app",
    }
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
            ("general", Some("This app")),
            (
                "keybindings",
                Some("This app \u{b7} includes commands added by extensions"),
            ),
            ("hosts", Some("This app \u{b7} the machines it connects to")),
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
        let bounds = measure(cx, |_, cx| {
            section_title("Icons", None, cx).into_any_element()
        });
        assert_eq!(f32::from(bounds.size.height), 22.0 + 24.0 + 4.0);
    }
}

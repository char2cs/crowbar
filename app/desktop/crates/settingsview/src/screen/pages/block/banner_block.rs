mod trouble;

use gpui::{
    AnyElement, App, FontWeight, InteractiveElement as _, IntoElement, ParentElement as _,
    Styled as _, Window, div,
};
use settings::{BannerBlock, Record, Records, Tone};
use ui::{ScaledText, Surface, Theme};

use crate::frame::Frame;
use crate::frame::spacing;
use crate::screen::pages::block::banner_block::trouble::trouble;
use crate::screen::pages::records::written;

pub(crate) fn banner_block(
    frame: &Frame<'_>,
    banner: &BannerBlock,
    window: &Window,
    cx: &App,
) -> Option<AnyElement> {
    let Records::Ready(notices) = frame.records.records(banner.source()) else {
        return None;
    };
    let notice = notices.into_iter().next()?;
    let theme = Theme::of(window, cx);
    let selector = format!("banner-{}", banner.source());
    let banner = match notice.status_tone() {
        Some(Tone::Error) => trouble(frame.sink, (banner.source(), &notice), &theme),
        _ => caution(&notice, &theme),
    };
    Some(banner.debug_selector(move || selector).into_any_element())
}

fn caution(
    notice: &Record,
    theme: &Theme,
) -> gpui::Div {
    let palette = theme.palette(Surface::Window);
    let lines = notice
        .lines()
        .iter()
        .map(|line| div().child(written(line, theme)));
    div()
        .flex()
        .flex_col()
        .gap(spacing::HAIRLINE)
        .p(spacing::COMFORTABLE)
        .rounded_md()
        .border_1()
        .border_color(palette.warning())
        .font_family(theme.ui_family())
        .text_size(ScaledText::Sm.size(theme))
        .text_color(palette.foreground())
        .child(
            div()
                .font_weight(FontWeight::MEDIUM)
                .child(notice.title().to_owned()),
        )
        .children(lines)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{EXTENSION_RECORDS, EXTENSION_SAFE_MODE, Line, Record};

    use crate::screen::pages::records::test_support::open_with_lists;

    #[gpui::test]
    fn the_overview_shows_the_safe_mode_banner_only_while_the_list_has_a_notice(
        cx: &mut TestAppContext
    ) {
        let blamed = Record::new("safe-mode", "Safe mode").line(Line::plain("Blamed: dw"));
        let (_view, cx) = open_with_lists(
            cx,
            "extensions",
            vec![
                (EXTENSION_RECORDS, vec![]),
                (EXTENSION_SAFE_MODE, vec![blamed]),
            ],
        );
        assert!(cx.debug_bounds("banner-extensions-safe-mode").is_some());
        let (_view, cx) = open_with_lists(
            cx,
            "extensions",
            vec![(EXTENSION_RECORDS, vec![]), (EXTENSION_SAFE_MODE, vec![])],
        );
        assert!(cx.debug_bounds("banner-extensions-safe-mode").is_none());
    }
}

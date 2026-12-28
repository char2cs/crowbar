use gpui::{
    AnyElement, App, Div, FontWeight, InteractiveElement as _, IntoElement, ParentElement as _,
    Pixels, Styled as _, Window, div, px,
};
use settings::{BannerBlock, Record, Records, Tone};
use ui::{Icon, IconName, ScaledText, Surface, Theme, text_size};

use crate::frame::Frame;
use crate::frame::spacing;
use crate::interaction::Sink;
use crate::screen::pages::records::{action_buttons, written};

const GAP: Pixels = px(10.0);
const INSET: Pixels = px(12.0);
const ENDS: Pixels = px(10.0);
const CORNER: Pixels = px(12.0);
const ICON: Pixels = px(16.0);
const WASH: f32 = 0.08;
const TEXT: gpui::Rems = text_size::of(13.0);
const TEXT_BASIS: Pixels = px(140.0);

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
) -> Div {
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

fn trouble(
    sink: &Sink,
    (source, notice): (&str, &Record),
    theme: &Theme,
) -> Div {
    let palette = theme.palette(Surface::Window);
    let lines = notice.lines().iter().enumerate().map(|(index, line)| {
        let selector = format!("banner-line-{source}-{index}");
        div()
            .debug_selector(move || selector)
            .text_size(ScaledText::Sm.size(theme))
            .text_color(palette.muted_foreground())
            .child(written(line, theme))
    });
    let text = div()
        .flex_grow(1.0)
        .flex_shrink(1.0)
        .flex_basis(TEXT_BASIS)
        .min_w_0()
        .child(notice.title().to_owned())
        .children(lines);
    let icon = Icon::new(IconName::WarningCircle)
        .size(ICON)
        .color(palette.destructive());
    div()
        .flex()
        .flex_wrap()
        .items_center()
        .gap(GAP)
        .px(INSET)
        .py(ENDS)
        .rounded(CORNER)
        .bg(palette.destructive().opacity(WASH))
        .font_family(theme.ui_family())
        .text_size(TEXT)
        .text_color(palette.foreground())
        .child(div().flex_none().child(icon))
        .child(text)
        .children(action_buttons(sink, (source, notice)))
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, px};
    use settings::{
        EXTENSION_RECORDS, EXTENSION_SAFE_MODE, ExtensionSection, Line, Record, RecordAction, Tone,
    };

    use crate::screen::pages::records::test_support::{
        extension_backend, open_backed, open_with_lists,
    };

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

    #[gpui::test]
    fn a_crash_is_told_under_the_title_with_its_restart(cx: &mut TestAppContext) {
        let source = ExtensionSection::Trouble.source("git");
        let crashed = Record::new("git", "Git crashed: out of memory")
            .status(Tone::Error)
            .line(Line::plain("Switched off after crashing 3 times"))
            .action(RecordAction::text("restart", "Restart"));
        let lists = vec![
            (EXTENSION_RECORDS, vec![Record::new("git", "Git")]),
            (source.as_str(), vec![crashed]),
        ];
        let (harness, cx) = open_backed(cx, "extension-git", (extension_backend(lists), None));
        let title = cx.debug_bounds("page-title").unwrap();
        let banner = cx.debug_bounds("banner-extension-trouble:git").unwrap();
        assert_eq!(banner.top() - title.bottom(), px(12.0));
        assert_eq!(banner.right(), title.right());
        assert!(
            cx.debug_bounds("banner-line-extension-trouble:git-0")
                .is_some()
        );
        let restart = cx.debug_bounds("record-action-git-restart").unwrap();
        cx.simulate_click(restart.center(), Modifiers::none());
        let (from, record, _) = harness.backend.commands().pop().unwrap();
        assert_eq!((from, record), (source, "git".to_owned()));
    }
}

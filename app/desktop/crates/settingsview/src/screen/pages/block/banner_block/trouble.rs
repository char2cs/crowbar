use gpui::{Div, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, div, px};
use settings::Record;
use ui::{Icon, IconName, ScaledText, Surface, Theme, text_size};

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

pub(super) fn trouble(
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
    use settings::{EXTENSION_RECORDS, ExtensionSection, Line, Record, RecordAction, Tone};

    use crate::screen::pages::records::test_support::{extension_backend, open_backed};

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

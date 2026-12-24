use gpui::{
    BoxShadow, Div, FontWeight, Hsla, InteractiveElement as _, ParentElement as _, Pixels,
    Stateful, StatefulInteractiveElement as _, Styled as _, div, point, px, rgba,
};
use ui::text_size;
use ui::{Palette, Surface, Theme};

const TITLE: &str = "Crowbar's backend keeps crashing";
const EXPLANATION: &str = "Crowbar stopped restarting it on its own. Your open tabs and unsaved edits are kept; nothing reconnects until the backend runs again.";
const WIDTH: Pixels = px(560.0);
const MAX_HEIGHT: Pixels = px(760.0);
const GAP: Pixels = px(14.0);
const PADDING: Pixels = px(24.0);
const CORNER: Pixels = px(16.0);
const SHADOW_INK: u32 = 0x0000_0073;
const SHADOW_DROP: Pixels = px(24.0);
const SHADOW_BLUR: Pixels = px(70.0);
const SHADOW_SPREAD: Pixels = px(-20.0);
const TITLE_TEXT: Pixels = px(28.0);
const TITLE_LINE: gpui::Rems = text_size::of(34.0);
const BODY_TEXT: gpui::Rems = text_size::of(13.5);
const BODY_LINE: gpui::Rems = text_size::of(20.0);
const REPORT_SIDE: Pixels = px(12.0);
const REPORT_ENDS: Pixels = px(10.0);
const REPORT_MAX_HEIGHT: Pixels = px(150.0);
const REPORT_CORNER: Pixels = px(10.0);
const REPORT_TEXT: gpui::Rems = text_size::of(11.5);
const REPORT_LINE: gpui::Rems = text_size::of(17.0);
const FAILURE_TEXT: gpui::Rems = text_size::of(12.0);
const FAILURE_LINE: gpui::Rems = text_size::of(16.0);

fn shadow(ring: Hsla) -> Vec<BoxShadow> {
    let drop = BoxShadow {
        color: rgba(SHADOW_INK).into(),
        offset: point(px(0.0), SHADOW_DROP),
        blur_radius: SHADOW_BLUR,
        spread_radius: SHADOW_SPREAD,
        inset: false,
    };
    let edge = BoxShadow {
        color: ring,
        offset: point(px(0.0), px(0.0)),
        blur_radius: px(0.0),
        spread_radius: ui::stroke::HAIRLINE,
        inset: false,
    };
    vec![drop, edge]
}

pub(super) fn card(palette: &Palette) -> Div {
    div()
        .debug_selector(|| "daemon-crash-panel".into())
        .relative()
        .flex()
        .flex_col()
        .flex_none()
        .w(WIDTH)
        .max_h(MAX_HEIGHT)
        .gap(GAP)
        .p(PADDING)
        .rounded(CORNER)
        .bg(palette.pane_background())
        .shadow(shadow(palette.border()))
}

pub(super) fn heading(theme: &Theme) -> Div {
    div()
        .font_family(theme.heading_family())
        .font_weight(FontWeight::NORMAL)
        .text_size(TITLE_TEXT)
        .line_height(TITLE_LINE)
        .child(TITLE)
}

pub(super) fn explanation() -> Div {
    div()
        .text_size(BODY_TEXT)
        .line_height(BODY_LINE)
        .child(EXPLANATION)
}

pub(super) fn report_box(
    report: &str,
    theme: &Theme,
) -> Stateful<Div> {
    div()
        .id("crash-report")
        .max_h(REPORT_MAX_HEIGHT)
        .overflow_y_scroll()
        .px(REPORT_SIDE)
        .py(REPORT_ENDS)
        .rounded(REPORT_CORNER)
        .bg(theme.palette(Surface::Window).muted())
        .font_family(theme.mono_family())
        .text_size(REPORT_TEXT)
        .line_height(REPORT_LINE)
        .debug_selector(|| "crash-report".into())
        .child(report.to_owned())
}

pub(super) fn failure_line(
    reason: &str,
    palette: &Palette,
) -> Div {
    div()
        .text_size(FAILURE_TEXT)
        .line_height(FAILURE_LINE)
        .text_color(palette.destructive())
        .child(format!("Restart failed: {reason}"))
}

#[cfg(test)]
mod tests {
    use gpui::{Context, IntoElement, Render, TestAppContext, Window};

    use super::*;

    struct Shown;

    impl Render for Shown {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let long = "line\n".repeat(80);
            div().child(report_box(&long, &Theme::default()))
        }
    }

    #[gpui::test]
    fn a_long_report_scrolls_inside_150_pixels(cx: &mut TestAppContext) {
        let (_, window) = cx.add_window_view(|_, _| Shown);
        window.run_until_parked();
        let report = window.debug_bounds("crash-report").expect("the report");
        assert_eq!(report.size.height, REPORT_MAX_HEIGHT);
    }
}

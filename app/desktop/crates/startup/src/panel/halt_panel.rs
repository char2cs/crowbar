use std::rc::Rc;
use ui::text_size;

use gpui::{
    App, BoxShadow, Div, FontWeight, Hsla, InteractiveElement as _, ParentElement as _, Pixels,
    Stateful, StatefulInteractiveElement as _, Styled as _, Window, div, point, px, rgb, rgba,
};
use ui::{Appearance, StageAction, StagePanel, Surface, Theme};

use crate::flip_board::{BoardRun, FlipBoard, failed_ink};
use crate::host_contract::actions::Actions;
use crate::host_contract::command::Command;
use crate::host_contract::report::{HaltReason, HaltReport, MigrationStep};

const TITLE: &str = "Crowbar could not start";
const WIDTH: Pixels = px(525.0);
const CARD_TOP: Pixels = px(26.0);
const CARD_PADDING: Pixels = px(14.0);
const CARD_CORNER: Pixels = px(14.0);
const CARD_GAP: Pixels = px(10.0);
const CARD_TEXT: gpui::Rems = text_size::of(13.0);
const HEADER_GAP: Pixels = px(8.0);
const SHADOW_INK: u32 = 0x0000_0059;
const SHADOW_DROP: Pixels = px(10.0);
const SHADOW_BLUR: Pixels = px(30.0);
const SHADOW_SPREAD: Pixels = px(-18.0);
const BADGE_SIDE: Pixels = px(8.0);
const BADGE_ENDS: Pixels = px(2.0);
const BADGE_FILL: u32 = 0xd034_2c1f;
const BADGE_DARK_INK: u32 = 0x00ff_8a80;
const BADGE_TEXT: gpui::Rems = text_size::of(11.0);
const BADGE_LINE: gpui::Rems = text_size::of(16.0);
const MESSAGE_SIDE: Pixels = px(12.0);
const MESSAGE_ENDS: Pixels = px(10.0);
const MESSAGE_MAX_HEIGHT: Pixels = px(150.0);
const MESSAGE_CORNER: Pixels = px(10.0);
const MESSAGE_TEXT: gpui::Rems = text_size::of(11.5);
const MESSAGE_LINE: gpui::Rems = text_size::of(17.0);
const BACKUP_LABEL: gpui::Rems = text_size::of(12.0);

fn heading(
    report: &HaltReport,
    reached: Option<&MigrationStep>,
) -> Option<String> {
    let placed = reached.map(MigrationStep::label);
    placed.or_else(|| report.step_name().map(str::to_owned))
}

fn badge_ink(appearance: Appearance) -> Hsla {
    if appearance == Appearance::Dark {
        return rgb(BADGE_DARK_INK).into();
    }
    failed_ink()
}

fn badge(
    code: &str,
    theme: &Theme,
) -> Div {
    div()
        .flex_none()
        .px(BADGE_SIDE)
        .py(BADGE_ENDS)
        .rounded_full()
        .bg(rgba(BADGE_FILL))
        .text_color(badge_ink(theme.appearance()))
        .font_family(theme.mono_family())
        .text_size(BADGE_TEXT)
        .line_height(BADGE_LINE)
        .debug_selector(|| "startup-code".into())
        .child(code.to_owned())
}

fn header(
    report: &HaltReport,
    reached: Option<&MigrationStep>,
    theme: &Theme,
) -> Option<Div> {
    let title = heading(report, reached);
    let code = report.reason();
    let shown = title.is_some() || code.is_some();
    let title = div()
        .flex_1()
        .min_w_0()
        .font_weight(FontWeight::BOLD)
        .children(title);
    shown.then(|| {
        div()
            .flex()
            .items_center()
            .justify_between()
            .gap(HEADER_GAP)
            .child(title)
            .children(code.map(|code| badge(code, theme)))
    })
}

fn message_box(
    message: &str,
    theme: &Theme,
) -> Stateful<Div> {
    div()
        .id("startup-halt-message")
        .w_full()
        .max_h(MESSAGE_MAX_HEIGHT)
        .overflow_y_scroll()
        .px(MESSAGE_SIDE)
        .py(MESSAGE_ENDS)
        .rounded(MESSAGE_CORNER)
        .bg(theme.palette(Surface::Window).muted())
        .font_family(theme.mono_family())
        .text_size(MESSAGE_TEXT)
        .line_height(MESSAGE_LINE)
        .debug_selector(|| "startup-message".into())
        .child(message.to_owned())
}

fn backup_row(
    path: &str,
    theme: &Theme,
) -> Div {
    let label = div()
        .flex_none()
        .text_size(BACKUP_LABEL)
        .text_color(theme.palette(Surface::Window).muted_foreground())
        .child("Backup");
    let kept = div()
        .flex_1()
        .min_w_0()
        .font_family(theme.mono_family())
        .text_size(MESSAGE_TEXT)
        .child(path.to_owned());
    div()
        .flex()
        .items_baseline()
        .gap(CARD_GAP)
        .debug_selector(|| "startup-backup".into())
        .child(label)
        .child(kept)
}

fn card_shadow(ring: Hsla) -> Vec<BoxShadow> {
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

fn card(
    report: &HaltReport,
    reached: Option<&MigrationStep>,
    theme: &Theme,
) -> Div {
    let palette = theme.palette(Surface::Window);
    div()
        .flex()
        .flex_col()
        .w_full()
        .gap(CARD_GAP)
        .mt(CARD_TOP)
        .p(CARD_PADDING)
        .rounded(CARD_CORNER)
        .bg(palette.background())
        .shadow(card_shadow(palette.border()))
        .text_size(CARD_TEXT)
        .debug_selector(|| "startup-why".into())
        .children(header(report, reached, theme))
        .child(message_box(report.message(), theme))
        .children(report.backup().map(|path| backup_row(path, theme)))
}

fn performs(
    command: Command,
    actions: &Rc<dyn Actions>,
) -> impl Fn(&mut Window, &mut App) + 'static {
    let actions = Rc::clone(actions);
    move |_, cx| actions.perform(command, cx)
}

pub(crate) fn halt_panel(
    report: &HaltReport,
    reached: Option<&MigrationStep>,
    actions: &Rc<dyn Actions>,
    theme: &Theme,
) -> StagePanel {
    let board = reached.map(|step| FlipBoard::new(step, BoardRun::Failed));
    let body = div()
        .flex()
        .flex_col()
        .items_center()
        .w(WIDTH)
        .children(board)
        .child(card(report, reached, theme));
    let reason = HaltReason::from_code(report.reason());
    let (log, quit) = (Command::OpenLog, Command::Quit);
    let open_log = reason
        .has_log()
        .then(|| StageAction::quiet(log.id(), log.label()).on_press(performs(log, actions)));
    let panel = StagePanel::new(TITLE)
        .paragraph(reason.explanation())
        .paragraph(reason.afterwards())
        .body(body);
    open_log
        .into_iter()
        .fold(panel, StagePanel::action)
        .action(StageAction::primary(quit.id(), quit.label()).on_press(performs(quit, actions)))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::measure;

    #[test]
    fn the_card_is_headed_by_the_step_as_far_as_it_is_known() {
        let step = MigrationStep::new(6, "chat-ledger", 2, 5);
        let report = HaltReport::new("full");
        let named = report.clone().at_step(6, "chat-ledger");
        let placed = Some("Step 2 of 5: chat-ledger".to_owned());
        assert_eq!(heading(&named, Some(&step)), placed);
        assert_eq!(heading(&named, None), Some("chat-ledger".to_owned()));
        assert_eq!(heading(&report, None), None);
    }

    #[test]
    fn the_badge_s_ink_lightens_on_a_dark_theme() {
        assert_eq!(badge_ink(Appearance::Light), failed_ink());
        assert_eq!(badge_ink(Appearance::Dark), rgb(BADGE_DARK_INK).into());
    }

    fn height_of(
        cx: &mut TestAppContext,
        report: HaltReport,
    ) -> f32 {
        let built = move |window: &mut Window, cx: &mut App| {
            div()
                .w(WIDTH)
                .child(card(&report, None, &Theme::of(window, cx)))
        };
        f32::from(measure(cx, built).size.height)
    }

    #[gpui::test]
    fn a_long_message_scrolls_instead_of_growing_the_card(cx: &mut TestAppContext) {
        let long = height_of(cx, HaltReport::new("line\n".repeat(80)));
        let longer = height_of(cx, HaltReport::new("line\n".repeat(160)));
        let short = height_of(cx, HaltReport::new("line"));
        assert!((long - longer).abs() < f32::EPSILON, "{long} {longer}");
        assert!(short < long, "{short} {long}");
    }
}

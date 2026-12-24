use std::sync::Arc;
use std::time::Instant;

use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, App, Div, ElementId, Font, FontFeatures, FontStyle, FontWeight, InteractiveElement,
    IntoElement, ParentElement, RenderOnce, SharedString, Stateful, StatefulInteractiveElement,
    Styled, Window, div, px, relative,
};
use sidebar::{Deadline, Expansion, Hold, Intent, RemovalTray, Row, Titling};
use ui::{ClickTarget as _, Icon, IconName, Palette, Surface, Theme, Tooltip, radius, spacing};

use crate::chrome::tone_color;
use crate::column::row_mark_view;
use crate::panels::chats::row_elements::RowGlyph;
use crate::panels::chats::row_elements::report;
use crate::panels::chats::row_elements::row_shell;
use crate::panels::chats::row_elements::{hovered_by, row_hover, row_wash, wash_share};
use crate::sidebar::{ICON_LARGE, ICON_SMALL, TEXT_BODY, TEXT_SMALL};
use crate::sidebar::{RowAction, RowHandler};

const BAR_INSET: f32 = 8.0;
const BAR_BOTTOM: f32 = 3.0;
const BAR_HEIGHT: f32 = 2.0;
const FIGURE: f32 = 11.0;
const TABULAR: &str = "tnum";

#[derive(IntoElement)]
struct RemovingRow {
    row: Row,
    hold: Hold,
    now: Instant,
    handler: RowHandler,
}

pub(crate) fn removing_element(
    (row, hold): (Row, Hold),
    now: Instant,
    handler: RowHandler,
) -> AnyElement {
    RemovingRow {
        row,
        hold,
        now,
        handler,
    }
    .into_any_element()
}

impl RenderOnce for RemovingRow {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Chrome);
        if self.hold.drain(self.now, RemovalTray::DRAIN) > 0.0 {
            window.request_animation_frame();
        }
        let countdown = self.countdown(theme.ui_family(), &palette);
        let id = ElementId::from(SharedString::from(format!(
            "removing-{}",
            self.row.id.as_str()
        )));
        let hover = row_hover(&id, window, cx);
        let wash = row_wash(&palette).opacity(wash_share(&hover, window, cx));
        let shell = row_shell(id, self.row.depth, &palette).bg(wash);
        hovered_by(shell, &hover)
            .children(glyph(&self.row, &palette))
            .child(title(&self.row, (theme.mono_family(), &palette)))
            .children(countdown.into_iter().flatten())
    }
}

impl RemovingRow {
    fn countdown(
        &self,
        family: &'static str,
        palette: &Palette,
    ) -> Option<[AnyElement; 3]> {
        let Deadline::At(_) = self.hold.deadline else {
            return None;
        };
        let left = self.hold.seconds_left(self.now).to_string();
        let keep = RowAction::Intent(Intent::Keep(self.row.id.clone()));
        let undo = SharedString::from(format!("keep-{}", self.row.id.as_str()));
        let button = keep_button(palette).on_click(report(&self.handler, keep));
        let drain = self.hold.drain(self.now, RemovalTray::DRAIN);
        Some([
            figure(left, family, palette).into_any_element(),
            Tooltip::new(undo, "Keep", button).into_any_element(),
            drain_bar(drain, palette).into_any_element(),
        ])
    }
}

fn title(
    row: &Row,
    (mono, palette): (&'static str, &Palette),
) -> Div {
    let name = div()
        .flex_1()
        .min_w_0()
        .truncate()
        .child(row.shown_label().to_owned());
    if row.draws_as_operation() {
        return name
            .font_family(mono)
            .text_size(TEXT_SMALL)
            .text_color(palette.muted_foreground());
    }
    name.text_size(TEXT_BODY)
        .when(row.titling == Titling::Provisional, Styled::italic)
}

fn drain_bar(
    drain: f32,
    palette: &Palette,
) -> Div {
    let fill = div()
        .h_full()
        .w(relative(drain))
        .rounded(radius::FULL)
        .bg(palette.destructive());
    div()
        .debug_selector(|| "removing-drain".into())
        .absolute()
        .left(px(BAR_INSET))
        .right(px(BAR_INSET))
        .bottom(px(BAR_BOTTOM))
        .h(px(BAR_HEIGHT))
        .child(fill)
}

fn glyph(
    row: &Row,
    palette: &Palette,
) -> Option<Div> {
    let drawn = match RowGlyph::of(row, Expansion::Expanded)? {
        RowGlyph::Icon(name) => Icon::new(name)
            .color(palette.foreground())
            .into_any_element(),
        RowGlyph::Lead(name, tone) => Icon::new(name)
            .color(tone_color(tone, palette))
            .into_any_element(),
        RowGlyph::Mark => row_mark_view(row.mark.as_ref()?, palette),
    };
    let frame = div().flex().flex_none().items_center().justify_center();
    Some(frame.size(ICON_LARGE).child(drawn))
}

fn figure(
    text: String,
    family: &'static str,
    palette: &Palette,
) -> Div {
    let tabular = Font {
        family: family.into(),
        features: FontFeatures(Arc::new(vec![(TABULAR.into(), 1)])),
        fallbacks: None,
        weight: FontWeight::NORMAL,
        style: FontStyle::Normal,
    };
    div()
        .debug_selector(|| "removing-seconds".into())
        .flex_none()
        .text_size(px(FIGURE))
        .font(tabular)
        .text_color(palette.muted_foreground())
        .child(text)
}

fn keep_button(palette: &Palette) -> Stateful<Div> {
    let (fill, ink) = (palette.sidebar_element_hover(), palette.foreground());
    let hovered = move |style: gpui::StyleRefinement| style.bg(fill).text_color(ink);
    let undo = Icon::new(IconName::ArrowUUpLeftBold).size(ICON_SMALL);
    div()
        .id("keep")
        .debug_selector(|| "keep-button".into())
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .p(spacing::STEP_1_5)
        .rounded(radius::LG)
        .cursor_pointer()
        .text_color(palette.muted_foreground())
        .hover(hovered)
        .click_target()
        .child(undo)
}

#[cfg(test)]
mod tests {
    use std::time::{Duration, Instant};

    use gpui::TestAppContext;

    use std::rc::Rc;

    use super::*;
    use sidebar::{RemovalKind, RowId, RowKind};

    use crate::test_support::{chat, hover, measure, mount, recording_handler};

    #[gpui::test]
    fn a_held_row_keeps_its_height_while_it_drains(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let now = Instant::now();
        let hold = Hold {
            row: RowId::from("chat"),
            kind: RemovalKind::Chat,
            label: "x".into(),
            deadline: Deadline::At(now + Duration::from_secs(4)),
            run: None,
        };
        let bounds = measure(cx, move |_, _| RemovingRow {
            row: chat("x"),
            hold: hold.clone(),
            now,
            handler: Rc::clone(&handler),
        });
        assert_eq!(f32::from(bounds.size.height), 40.0);
    }

    #[gpui::test]
    fn the_undo_button_says_it_keeps_the_row(cx: &mut TestAppContext) {
        let (handler, _) = recording_handler();
        let now = Instant::now();
        let hold = Hold {
            row: RowId::from("chat"),
            kind: RemovalKind::Chat,
            label: "x".into(),
            deadline: Deadline::At(now + Duration::from_secs(4)),
            run: None,
        };
        let cx = mount(cx, move |_, _| RemovingRow {
            row: chat("x"),
            hold: hold.clone(),
            now,
            handler: Rc::clone(&handler),
        });
        hover(cx, "keep-button");
        assert!(cx.debug_bounds("tooltip-keep-chat").is_some());
    }

    #[gpui::test]
    fn a_row_held_for_an_open_dialog_neither_counts_down_nor_offers_undo(cx: &mut TestAppContext) {
        let now = Instant::now();
        let cases = [
            (Deadline::At(now + Duration::from_secs(4)), true),
            (Deadline::AwaitsConfirmation, false),
        ];
        for (deadline, counting) in cases {
            let (handler, _) = recording_handler();
            let hold = Hold {
                row: RowId::from("chat"),
                kind: RemovalKind::Chat,
                label: "x".into(),
                deadline,
                run: None,
            };
            let cx = mount(&mut *cx, move |_, _| RemovingRow {
                row: chat("x"),
                hold: hold.clone(),
                now,
                handler: Rc::clone(&handler),
            });
            let drawn = ["removing-seconds", "keep-button", "removing-drain"]
                .map(|part| cx.debug_bounds(part).is_some());
            assert_eq!(drawn, [counting; 3], "{deadline:?}");
        }
    }

    #[test]
    fn a_held_thread_has_no_glyph_and_a_folder_keeps_it() {
        let palette = Theme::default().palette(Surface::Chrome);
        let folder = Row::new("f", RowKind::Folder, 1, "src");
        assert!(glyph(&chat("x"), &palette).is_none());
        assert!(glyph(&folder, &palette).is_some());
    }

    #[gpui::test]
    fn keep_is_a_square_icon_button_with_no_label(cx: &mut TestAppContext) {
        let palette = Theme::default().palette(Surface::Chrome);
        let cx = mount(cx, move |_, _| {
            div()
                .flex()
                .child(keep_button(&palette).debug_selector(|| "keep".into()))
        });
        let bounds = cx.debug_bounds("keep").unwrap_or_default();
        assert_eq!(
            f32::from(bounds.size.width),
            24.0,
            "12px glyph, 6px padding"
        );
    }
}

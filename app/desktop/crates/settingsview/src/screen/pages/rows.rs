mod controls;
mod reset_button;

use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, FocusHandle, FontWeight, InteractiveElement as _, IntoElement, ParentElement, Pixels,
    StatefulInteractiveElement as _, Styled, Window, div, px,
};
use settings::{LabelStyle, Row};
use ui::text_size;
use ui::{ClickTarget as _, ScaledText, Surface, Theme, radius};

use crate::frame::Frame;
use crate::frame::element_id;
use crate::frame::spacing;
use crate::interaction::Intent;
use crate::screen::pages::rows::controls::control_view;
use crate::screen::pages::rows::reset_button::reset_button;

const MIN_HEIGHT: f32 = 52.0;
const TEXT_BASIS: f32 = 96.0;
const LABEL_LINE: f32 = 20.0;
const LABEL_TEXT: f32 = 13.0;
const LABEL_TEXT_LINE: f32 = 18.0;
const CAPTION_LEADING: f32 = 1.5;
const HELP_LEADING: f32 = 1.45;
const HELP_TOP: f32 = 2.0;
const WASH: f32 = 0.5;
const DISABLED_OPACITY: f32 = 0.64;
const TAG_GAP: Pixels = px(8.0);
const TAG_INSET: Pixels = px(7.0);
const TAG_PAD: Pixels = px(1.0);
const TAG_TEXT: gpui::Rems = text_size::of(10.5);
const TAG_LINE: gpui::Rems = text_size::of(15.0);
const TAG_TINT: f32 = 0.16;

pub(crate) fn row_view(
    frame: &Frame<'_>,
    row: &Row,
    (window, cx): (&mut Window, &mut App),
) -> impl IntoElement {
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let key = row.key().as_str().to_owned();
    let focused = key.clone();
    let within = control_focus(row, window, cx).contains_focused(window, cx);
    div()
        .id(element_id("row", row.key().as_str()))
        .debug_selector(move || format!("row-{key}"))
        .flex()
        .flex_wrap()
        .items_center()
        .justify_between()
        .gap_x(spacing::GENEROUS)
        .gap_y(spacing::SNUG)
        .min_h(px(MIN_HEIGHT))
        .py(spacing::SNUG)
        .border_b_1()
        .border_color(palette.muted())
        .font_family(theme.ui_family())
        .text_size(ScaledText::Sm.size(&theme))
        .when(within, |row| {
            row.bg(palette.muted().opacity(WASH))
                .debug_selector(move || format!("row-within-{focused}"))
        })
        .on_click(frame.sink.send(Intent::Activate(row.clone())))
        .child(text_column(frame, row, window, cx))
        .child(control_column(frame, row, (window, cx)))
        .click_target()
}

fn control_column(
    frame: &Frame<'_>,
    row: &Row,
    (window, cx): (&mut Window, &mut App),
) -> impl IntoElement {
    let key = row.key().as_str().to_owned();
    let off = !frame.state.row_enabled(row);
    div()
        .id(element_id("control", row.key().as_str()))
        .track_focus(&control_focus(row, window, cx))
        .debug_selector(move || format!("row-control-{key}"))
        .max_w_full()
        .min_w_0()
        .when(off, |control| control.opacity(DISABLED_OPACITY).occlude())
        .on_click(|_, _, cx| cx.stop_propagation())
        .child(control_view(frame, row, (window, cx)))
}

fn control_focus(
    row: &Row,
    window: &mut Window,
    cx: &mut App,
) -> FocusHandle {
    let key = element_id("within", row.key().as_str());
    let focus = window.use_keyed_state(key, cx, |_, cx| cx.focus_handle());
    focus.read(cx).clone()
}

fn text_column(
    frame: &Frame<'_>,
    row: &Row,
    window: &Window,
    cx: &App,
) -> impl IntoElement {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let description = frame.state.description(row).map(|text| {
        div()
            .mt(px(HELP_TOP))
            .line_height(gpui::relative(HELP_LEADING))
            .text_color(palette.muted_foreground())
            .child(text.to_owned())
    });
    let key = row.key().as_str().to_owned();
    div()
        .flex_grow(1.0)
        .flex_shrink(1.0)
        .flex_basis(px(TEXT_BASIS))
        .min_w_0()
        .debug_selector(move || format!("row-text-{key}"))
        .child(label_line(frame, row, window, cx))
        .children(description)
}

fn label_line(
    frame: &Frame<'_>,
    row: &Row,
    window: &Window,
    cx: &App,
) -> gpui::AnyElement {
    let key = row.key().as_str().to_owned();
    div()
        .flex()
        .flex_wrap()
        .items_center()
        .gap(spacing::SNUG)
        .min_h(px(LABEL_LINE))
        .child(
            div()
                .flex()
                .flex_wrap()
                .items_center()
                .min_w_0()
                .child(
                    label_text(row.label_style(), window, cx)
                        .debug_selector(move || format!("row-label-{key}"))
                        .child(row.label().to_owned()),
                )
                .children(host_tag(frame, row, window, cx)),
        )
        .child(reset_button(frame, row, window, cx))
        .into_any_element()
}

fn host_tag(
    frame: &Frame<'_>,
    row: &Row,
    window: &Window,
    cx: &App,
) -> Option<gpui::Div> {
    let host = frame.state.engine_host().filter(|_| row.is_host_stored())?;
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let text = format!("on {}", host.name);
    let selector = format!("row-tag-{}-{text}", row.key().as_str());
    let tag = div()
        .debug_selector(move || selector)
        .ml(TAG_GAP)
        .px(TAG_INSET)
        .py(TAG_PAD)
        .rounded(radius::FULL)
        .bg(palette.primary().opacity(TAG_TINT))
        .font_family(theme.mono_family())
        .text_size(TAG_TEXT)
        .line_height(TAG_LINE)
        .text_color(palette.foreground())
        .child(text);
    Some(tag)
}

fn label_text(
    style: LabelStyle,
    window: &Window,
    cx: &App,
) -> gpui::Div {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    match style {
        LabelStyle::Caption => div()
            .line_height(gpui::relative(CAPTION_LEADING))
            .text_color(palette.muted_foreground()),
        LabelStyle::Label => div()
            .text_size(text_size::of(LABEL_TEXT))
            .line_height(text_size::of(LABEL_TEXT_LINE))
            .font_weight(FontWeight::MEDIUM)
            .text_color(palette.foreground()),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use settings::Read as _;

    use crate::interaction::Intent;
    use crate::test_support::{inspect, open, row, run};

    #[gpui::test]
    fn a_row_keeps_its_control_beside_its_text_however_narrow(cx: &mut TestAppContext) {
        let (_, cx) = open(cx, "appearance");
        for width in [900.0, 400.0] {
            cx.simulate_resize(gpui::size(gpui::px(width), gpui::px(900.0)));
            cx.run_until_parked();
            let row = cx.debug_bounds("row-iconTheme").unwrap();
            let text = cx.debug_bounds("row-text-iconTheme").unwrap();
            let control = cx.debug_bounds("row-select-iconTheme").unwrap();
            assert!(control.left() >= text.right() + gpui::px(16.0), "{width}");
            assert!(row.size.height >= gpui::px(52.0), "{width}: {row:?}");
            assert_eq!(control.size.height, gpui::px(28.0), "{width}");
        }
    }

    #[gpui::test]
    fn a_label_grows_with_the_ui_font_size(cx: &mut TestAppContext) {
        let (_, cx) = open(cx, "appearance");
        let before = cx.debug_bounds("row-label-iconTheme").unwrap_or_default();
        let text = cx.debug_bounds("row-text-iconTheme").unwrap_or_default();
        cx.update(|window, cx| {
            let theme = ui::Theme::app(cx).with_ui_font_size(24.0);
            window.set_rem_size(theme.rem_size());
            theme.install(cx);
        });
        cx.run_until_parked();
        let after = cx.debug_bounds("row-label-iconTheme").unwrap_or_default();
        let grown = cx.debug_bounds("row-text-iconTheme").unwrap_or_default();
        assert_eq!(before.size.height, gpui::px(18.0));
        assert_eq!(after.size.height.round(), gpui::px(29.0), "18px x 1.6");
        assert!(grown.size.height > text.size.height, "{text:?} {grown:?}");
    }

    #[gpui::test]
    fn the_keymap_preset_is_named_by_a_caption_that_scales_with_the_ui(cx: &mut TestAppContext) {
        let (_, cx) = open(cx, "keybindings");
        cx.update(|_, cx| ui::Theme::app(cx).with_ui_font_size(24.0).install(cx));
        cx.run_until_parked();
        let caption = cx
            .debug_bounds("row-label-keybindingPreset")
            .unwrap_or_default();
        assert_eq!(
            caption.size.height.round(),
            gpui::px(29.0),
            "12px x 1.6 on 1.5 leading"
        );
    }

    #[gpui::test]
    fn an_invalid_row_swaps_its_description_for_the_invalid_text(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "browser");
        let target = row("browserCustomSearchUrl");
        let normal = inspect(&harness, cx, |view| {
            view.state.description(&target).map(str::to_owned)
        });
        let typed = ui::TextInputEvent::Changed("nope".to_owned());
        run(&harness, Intent::Edit(target.clone(), typed), cx);
        let invalid = inspect(&harness, cx, |view| {
            view.state.description(&target).map(str::to_owned)
        });
        assert_ne!(normal, invalid);
    }

    fn click_description(
        cx: &mut gpui::VisualTestContext,
        selector: &'static str,
    ) {
        let text = cx.debug_bounds(selector).unwrap();
        cx.simulate_click(text.center(), gpui::Modifiers::none());
        cx.run_until_parked();
    }

    #[gpui::test]
    fn a_row_keeps_its_wash_while_its_select_holds_focus_after_a_pick(cx: &mut TestAppContext) {
        ui::testing::answer_menus(cx, |_| Some(vec![1]));
        let (harness, cx) = open(cx, "appearance");
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.run_until_parked();
        assert!(cx.debug_bounds("row-within-iconTheme").is_none());
        click_description(cx, "row-select-iconTheme");
        cx.run_until_parked();
        assert!(cx.debug_bounds("row-within-iconTheme").is_some());
    }

    #[gpui::test]
    fn a_click_on_the_row_text_toggles_its_switch(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "editor");
        click_description(cx, "row-text-wordWrap");
        assert_eq!(
            harness.backend.get(&settings::Key::new("wordWrap")),
            Some(settings::Value::Bool(true))
        );
    }

    #[gpui::test]
    fn host_held_rows_are_tagged_with_the_chosen_host(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "providers");
        assert!(
            cx.debug_bounds("row-tag-defaultPermissionLevel-on box")
                .is_some()
        );
        assert!(
            cx.debug_bounds("row-tag-chatIsDefaultPresentation-on box")
                .is_none()
        );
        run(&harness, Intent::ChooseEngineHost("local".to_owned()), cx);
        assert!(
            cx.debug_bounds("row-tag-defaultPermissionLevel-on This computer")
                .is_some()
        );
    }

    #[gpui::test]
    fn a_click_on_a_number_row_focuses_its_field(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "editor");
        click_description(cx, "row-text-fontSize");
        let focused = harness.view.update_in(cx, |view, window, cx| {
            let input = view.fields.get(&settings::Key::new("fontSize")).cloned();
            input.is_some_and(|input| input.focus_handle(cx).is_focused(window))
        });
        assert!(focused);
    }
}

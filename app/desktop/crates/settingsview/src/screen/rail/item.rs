use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, App, Div, ElementId, FontWeight, InteractiveElement, IntoElement, ParentElement,
    SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use settings::Page;
use ui::{HoverFill, Icon, IconWeight, Surface, Theme, Tooltip, radius};

use crate::frame::Frame;
use crate::frame::PaneWidth;
use crate::frame::icon_named;
use crate::frame::spacing;
use crate::intent::Intent;

const HEIGHT: f32 = 30.0;
const ICON: f32 = 16.0;
const TEXT: f32 = 13.0;

pub(super) fn rail_item(
    frame: &Frame<'_>,
    page: &Page,
    (window, cx): (&mut Window, &mut App),
) -> AnyElement {
    let theme = *Theme::of(cx);
    let palette = theme.palette(Surface::Window);
    let active = frame
        .state
        .page()
        .is_some_and(|selected| selected.id() == page.id());
    let name = format!("rail-{}", page.id());
    let id = ElementId::from(SharedString::from(name.clone()));
    let base = shape(&theme).text_color(palette.foreground());
    let fill = palette.muted();
    let wide = frame.width == PaneWidth::Wide;
    let item = HoverFill::new(id, fill)
        .apply(base, (window, cx))
        .when(active, |item| item.bg(fill))
        .cursor_pointer()
        .debug_selector(move || name)
        .on_click(frame.sink.send(Intent::Select(page.id().clone())))
        .children(
            icon_named(page.icon())
                .map(|icon| Icon::new(icon).weight(IconWeight::Duotone).size(px(ICON))),
        )
        .children(wide.then(|| label(page)));
    if wide {
        return item.into_any_element();
    }
    let tip = SharedString::from(format!("rail-tip-{}", page.id()));
    Tooltip::new(tip, page.label().to_owned(), item).into_any_element()
}

fn shape(theme: &Theme) -> Div {
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(spacing::COMFORTABLE)
        .w_full()
        .h(px(HEIGHT))
        .px(spacing::COMFORTABLE)
        .rounded(radius::MD)
        .font_family(theme.ui_family())
        .text_size(px(TEXT))
        .font_weight(FontWeight::MEDIUM)
}

fn label(page: &Page) -> impl IntoElement + use<> {
    let selector = format!("rail-label-{}", page.id());
    div()
        .debug_selector(move || selector)
        .flex_1()
        .min_w_0()
        .overflow_hidden()
        .whitespace_nowrap()
        .text_ellipsis()
        .child(page.label().to_owned())
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::RailMove;

    use crate::intent::Intent;
    use crate::test_support::{inspect, open, run};

    fn selected_page(view: &crate::settings_view::SettingsView) -> Option<String> {
        view.state.page().map(|page| page.id().to_string())
    }

    #[gpui::test]
    fn selecting_and_moving_change_the_active_item(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let active = |harness: &crate::test_support::Harness, cx: &mut gpui::VisualTestContext| {
            inspect(harness, cx, selected_page)
        };
        run(&harness, Intent::Select("terminal".into()), cx);
        assert_eq!(active(&harness, cx), Some("terminal".to_owned()));
        run(&harness, Intent::Move(RailMove::Next), cx);
        assert_eq!(active(&harness, cx), Some("file-explorer".to_owned()));
    }
}

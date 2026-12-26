use gpui::prelude::FluentBuilder;
use gpui::{
    AnyElement, App, Div, ElementId, FontWeight, InteractiveElement, IntoElement, ParentElement,
    SharedString, StatefulInteractiveElement, Styled, Window, div, px,
};
use settings::Page;
use ui::text_size;
use ui::{ClickTarget as _, HoverFill, Icon, Surface, Theme, Tooltip, radius};

use crate::frame::Frame;
use crate::frame::PaneWidth;
use crate::frame::rail_icon;
use crate::frame::spacing;
use crate::interaction::Intent;
use crate::screen::rail::review_dot::review_dot;

const HEIGHT: f32 = 30.0;
const ICON: f32 = 16.0;
const TEXT: f32 = 13.0;

pub(super) fn rail_item(
    frame: &Frame<'_>,
    page: &Page,
    (window, cx): (&mut Window, &mut App),
) -> AnyElement {
    let theme = Theme::of(window, cx);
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
        .relative()
        .debug_selector(move || name)
        .on_click(frame.sink.send(Intent::Select(page.id().clone())))
        .children(rail_icon(page.icon()).map(|icon| Icon::new(icon).size(px(ICON))))
        .children(wide.then(|| label(page)))
        .children(review_dot(frame, page, window, cx))
        .click_target();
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
        .text_size(text_size::of(TEXT))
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

    use crate::interaction::Intent;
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

    #[gpui::test]
    fn every_rail_item_paints_its_icon(cx: &mut TestAppContext) {
        let (_harness, cx) = open(cx, "appearance");
        cx.run_until_parked();
        let schema = settings::default_schema().expect("the catalog");
        let bare: Vec<String> = schema
            .pages()
            .iter()
            .filter(|page| painted_in(&format!("rail-{}", page.id()), cx) == 0)
            .map(|page| page.id().to_string())
            .collect();
        assert_eq!(bare, Vec::<String>::new(), "rail items without a glyph");
    }

    fn painted_in(
        selector: &str,
        cx: &mut gpui::VisualTestContext,
    ) -> usize {
        let selector: &'static str = Box::leak(selector.to_owned().into_boxed_str());
        let item = cx.debug_bounds(selector).expect(selector);
        cx.update(|window, _| {
            let item = item.scale(window.scale_factor());
            let sprites = window.rendered_scene().monochrome_sprites.iter();
            sprites
                .filter(|sprite| item.contains(&sprite.bounds.center()))
                .count()
        })
    }
}

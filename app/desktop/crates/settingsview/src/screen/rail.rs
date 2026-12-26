mod group_heading;
mod host_menu;
mod item;
mod review_dot;

use gpui::{
    AnyElement, App, InteractiveElement as _, IntoElement, ParentElement, Pixels,
    StatefulInteractiveElement as _, Styled, Window, div, px,
};
use settings::PageGroup;
use ui::{ClickTarget as _, Icon, IconName, Surface, Theme, radius};

use crate::frame::Frame;
use crate::frame::PaneWidth;
use crate::frame::spacing;
use crate::screen::cover::empty_view;
use crate::screen::rail::group_heading::group_heading;
use crate::screen::rail::host_menu::host_menu;
use crate::screen::rail::item::rail_item;

const SEARCH_HEIGHT: Pixels = px(36.0);
const SEARCH_LEAD: Pixels = px(8.0);
const SEARCH_TRAIL: Pixels = px(6.0);
const SEARCH_ICON: Pixels = px(16.0);

pub(crate) fn rail(
    frame: &Frame<'_>,
    (window, cx): (&mut Window, &mut App),
) -> impl IntoElement {
    let wide = frame.width == PaneWidth::Wide;
    let entries = entries(frame, (window, &mut *cx));
    let empty = (wide && entries.is_empty()).then(|| empty_view(window, cx));
    let search = wide.then(|| search_field(frame, window, cx));
    div()
        .debug_selector(|| "settings-rail".to_owned())
        .flex_none()
        .w(frame.width.rail())
        .h_full()
        .flex()
        .flex_col()
        .gap(spacing::HAIRLINE)
        .py(spacing::ROOMY)
        .px(frame.width.rail_inset())
        .id("settings-rail")
        .overflow_y_scroll()
        .children(search)
        .children(entries)
        .children(empty)
}

fn entries(
    frame: &Frame<'_>,
    (window, cx): (&mut Window, &mut App),
) -> Vec<AnyElement> {
    let pages = frame.state.visible_pages();
    let before = std::iter::once(None).chain(pages.iter().map(|page| Some(page.group())));
    pages
        .iter()
        .zip(before)
        .flat_map(|(page, previous)| {
            let headed = frame.width == PaneWidth::Wide || previous.is_some();
            let heading = (headed && previous != Some(page.group()))
                .then(|| heading_of(frame, page.group(), window, cx));
            let item = rail_item(frame, page, (&mut *window, &mut *cx));
            heading.into_iter().chain([item])
        })
        .collect()
}

fn heading_of(
    frame: &Frame<'_>,
    group: PageGroup,
    window: &Window,
    cx: &App,
) -> AnyElement {
    let chip = (group == PageGroup::Engine)
        .then(|| host_menu(frame, window, cx))
        .flatten();
    group_heading(group, frame.width, chip, &Theme::of(window, cx))
}

fn search_field(
    frame: &Frame<'_>,
    window: &Window,
    cx: &App,
) -> impl IntoElement + use<> {
    let search = frame.search.clone();
    div()
        .id("settings-search")
        .debug_selector(|| "settings-search".to_owned())
        .flex_none()
        .flex()
        .items_center()
        .gap(spacing::SNUG)
        .h(SEARCH_HEIGHT)
        .mb(spacing::COMFORTABLE)
        .pl(SEARCH_LEAD)
        .pr(SEARCH_TRAIL)
        .rounded(radius::LG)
        .bg(Theme::of(window, cx).palette(Surface::Window).muted())
        .cursor_text()
        .on_click(move |_, window, cx| search.update(cx, |search, cx| search.focus(window, cx)))
        .child(Icon::new(IconName::MagnifyingGlass).size(SEARCH_ICON))
        .child(div().flex_1().min_w_0().child(frame.search.clone()))
        .click_target()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::interaction::Intent;
    use crate::test_support::{inspect, open, run};
    use ui::TextInputEvent;

    #[gpui::test]
    fn a_search_narrows_the_rail_and_clearing_it_brings_every_page_back(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let pages = |harness: &crate::test_support::Harness, cx: &mut gpui::VisualTestContext| {
            inspect(harness, cx, |view| view.state.visible_pages().len())
        };
        run(
            &harness,
            Intent::Search(TextInputEvent::Changed("scrollback".to_owned())),
            cx,
        );
        assert_eq!(pages(&harness, cx), 1);
        run(
            &harness,
            Intent::Search(TextInputEvent::Changed(String::new())),
            cx,
        );
        assert_eq!(
            pages(&harness, cx),
            settings::default_schema().unwrap().pages().len()
        );
    }

    fn rail_and_page(
        harness: &crate::test_support::Harness,
        cx: &mut gpui::VisualTestContext,
        query: &str,
    ) -> (Vec<String>, Option<String>) {
        let typed = Intent::Search(TextInputEvent::Changed(query.to_owned()));
        run(harness, typed, cx);
        inspect(harness, cx, |view| {
            let rail = view
                .state
                .visible_pages()
                .iter()
                .map(|page| page.label().to_owned())
                .collect();
            (rail, view.state.page().map(|page| page.label().to_owned()))
        })
    }

    #[gpui::test]
    fn a_search_lists_only_indexed_pages_and_opens_the_first(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let (rail, page) = rail_and_page(&harness, cx, "terminal");
        assert_eq!(rail, ["Terminal", "Agents"]);
        assert_eq!(page.as_deref(), Some("Terminal"));
        let (rail, _) = rail_and_page(&harness, cx, "a");
        for unindexed in ["Active sessions", "Keybindings", "Hosts"] {
            assert!(
                !rail.iter().any(|label| label == unindexed),
                "{unindexed} in {rail:?}"
            );
        }
    }

    fn width_of(
        selector: &'static str,
        cx: &mut gpui::VisualTestContext,
    ) -> Option<f32> {
        cx.debug_bounds(selector)
            .map(|bounds| f32::from(bounds.size.width))
    }

    fn resize(
        width: f32,
        cx: &mut gpui::VisualTestContext,
    ) {
        cx.simulate_resize(gpui::size(gpui::px(width), gpui::px(900.0)));
        cx.run_until_parked();
    }

    #[gpui::test]
    fn the_rail_collapses_when_the_view_is_620_wide_or_less(cx: &mut TestAppContext) {
        const CASES: &[(f32, f32)] = &[
            (900.0, 208.0),
            (621.0, 208.0),
            (620.0, 52.0),
            (400.0, 52.0),
            (900.0, 208.0),
        ];
        let (_, cx) = open(cx, "appearance");
        for &(pane, rail) in CASES {
            resize(pane, cx);
            assert_eq!(width_of("settings-rail", cx), Some(rail), "{pane}");
        }
    }

    #[gpui::test]
    fn a_narrow_rail_keeps_icons_and_dividers_only(cx: &mut TestAppContext) {
        let (_, cx) = open(cx, "appearance");
        resize(500.0, cx);
        assert!(cx.debug_bounds("settings-search").is_none());
        assert!(cx.debug_bounds("rail-label-appearance").is_none());
        assert!(cx.debug_bounds("rail-group-client").is_none());
        assert!(cx.debug_bounds("rail-divider-client").is_none());
        let divider = cx.debug_bounds("rail-divider-engine").unwrap();
        assert_eq!(f32::from(divider.size.height), 9.0);
        assert_eq!(width_of("rail-appearance", cx), Some(36.0));
    }

    #[gpui::test]
    fn a_group_with_no_matching_page_loses_its_heading(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        resize(900.0, cx);
        let typed = Intent::Search(TextInputEvent::Changed("terminal".to_owned()));
        run(&harness, typed, cx);
        assert!(cx.debug_bounds("rail-group-client").is_some());
        assert!(cx.debug_bounds("rail-group-engine").is_some());
        assert!(cx.debug_bounds("rail-group-extensions").is_none());
    }

    #[gpui::test]
    fn the_wheel_scrolls_a_rail_taller_than_the_dialog(cx: &mut TestAppContext) {
        let (_, cx) = open(cx, "appearance");
        cx.simulate_resize(gpui::size(gpui::px(760.0), gpui::px(480.0)));
        cx.run_until_parked();
        let first = |cx: &mut gpui::VisualTestContext| cx.debug_bounds("rail-appearance").unwrap();
        let before = first(cx);
        cx.simulate_event(gpui::ScrollEvent {
            position: before.center(),
            delta: gpui::ScrollDelta::Pixels(gpui::point(gpui::px(0.0), gpui::px(-60.0))),
            ..Default::default()
        });
        cx.run_until_parked();
        assert!(
            first(cx).top() < before.top(),
            "{:?} then {:?}",
            before,
            first(cx)
        );
    }
}

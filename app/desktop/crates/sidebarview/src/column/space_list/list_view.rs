use gpui::{
    AnyElement, App, Context, Div, FontWeight, InteractiveElement, IntoElement, ParentElement,
    Stateful, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::Intent;
use ui::{Glide, Icon, IconName, Motion, Pose, Surface, Theme};

use crate::column::space_list::outer_offset;
use crate::panels::row_shell;
use crate::sidebar::{ICON_LARGE, Sidebar, TEXT_BODY};

const GAP: f32 = 10.0;
const NEW_SPACE: &str = "New space";

impl Sidebar {
    pub(crate) fn returning(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let from = -outer_offset(self.panel.side());
        self.entering((self.tree_return, from), window, cx)
    }

    pub(crate) fn space_list_view(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let list = self.space_list.as_ref()?;
        let (motion, query, hits) = (list.motion, list.query.clone(), list.hits.clone());
        let body = match hits {
            Some(hits) => Self::hit_list(hits, cx),
            None => self.scrolled_spaces(window, cx),
        };
        let from = outer_offset(self.panel.side());
        let field = Self::search_field(&query, cx);
        let view = self
            .entering((motion, from), window, cx)
            .debug_selector(|| "space-list".into())
            .child(field)
            .child(body);
        Some(view.into_any_element())
    }

    fn scrolled_spaces(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let rows = self.spaces(window, cx);
        div()
            .id("space-list-rows")
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .overflow_y_scroll()
            .children(rows)
            .into_any_element()
    }

    fn spaces(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let spaces = self.read_spaces();
        let active = self.data.active_project();
        let mut rows: Vec<AnyElement> = spaces
            .iter()
            .map(|space| {
                let current = Pose::from(active.as_ref() == Some(&space.0.id));
                self.space_row((space, current), window, cx)
            })
            .collect();
        rows.extend(self.host_notes(spaces.len(), cx));
        rows.push(div().flex_none().h(px(GAP)).into_any_element());
        rows.push(Self::new_space_row(cx).into_any_element());
        rows
    }

    fn entering(
        &self,
        (glide, from): (Glide, f32),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        if glide.is_running(now, motion) {
            window.request_animation_frame();
        }
        let progress = glide.value(now, motion);
        div()
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .relative()
            .left(px(from * (1.0 - progress)))
            .opacity(progress.min(1.0))
    }

    fn new_space_row(cx: &mut Context<'_, Self>) -> impl IntoElement {
        let row = ("space-list-new", IconName::Plus, NEW_SPACE);
        action_row(row, cx).on_click(cx.listener(|this, _, window, cx| {
            this.apply(Intent::StartCreateSpace, window, cx);
        }))
    }
}

pub(super) fn action_row(
    (selector, icon, label): (&'static str, IconName, &'static str),
    cx: &App,
) -> Stateful<Div> {
    let palette = &Theme::of(cx).palette(Surface::Chrome);
    let hover = palette.sidebar_tab_hover();
    let label = div()
        .text_size(TEXT_BODY)
        .font_weight(FontWeight::MEDIUM)
        .child(label);
    row_shell(selector.into(), 0, palette)
        .debug_selector(move || selector.into())
        .flex_none()
        .cursor_pointer()
        .hover(move |style| style.bg(hover))
        .child(Icon::new(icon).size(ICON_LARGE))
        .child(label)
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{Entity, VisualTestContext};
    use sidebar::DockSide;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{press, shown};

    const ENTRY: Duration = Duration::from_millis(320);
    const FRAMES: usize = 3;

    fn stopped(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> Rc<Cell<Instant>> {
        let reading = Rc::new(Cell::new(Instant::now()));
        let seen = Rc::clone(&reading);
        sidebar.update(cx, |this, _| this.clock = Rc::new(move || seen.get()));
        reading
    }

    fn offset_of(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> f32 {
        let moved = cx.debug_bounds(selector).expect(selector);
        let header = cx.debug_bounds("sidebar-header").expect("a header");
        f32::from(moved.left() - header.left())
    }

    fn redraw(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) {
        sidebar.update(cx, |_, cx| cx.notify());
        cx.run_until_parked();
    }

    #[gpui::test]
    fn the_list_slides_in_from_the_outer_edge_and_the_tree_returns_from_the_other(
        cx: &mut TestAppContext
    ) {
        let cases = [(DockSide::Left, -14.0), (DockSide::Right, 14.0)];
        for (side, from) in cases {
            let (_, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let time = stopped(&sidebar, cx);
            press(cx, "space-button");
            assert_eq!(offset_of(cx, "space-list"), from, "{side:?} list at 0ms");
            time.set(time.get() + ENTRY);
            redraw(&sidebar, cx);
            assert_eq!(offset_of(cx, "space-list"), 0.0, "{side:?} list at rest");
            press(cx, "space-button");
            assert_eq!(offset_of(cx, "sidebar-tree"), -from, "{side:?} tree at 0ms");
            time.set(time.get() + ENTRY);
            redraw(&sidebar, cx);
            assert_eq!(offset_of(cx, "sidebar-tree"), 0.0, "{side:?} tree at rest");
        }
    }

    #[gpui::test]
    fn redrawing_the_open_list_reads_no_tree_and_lists_only_for_the_header(
        cx: &mut TestAppContext
    ) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        press(cx, "space-button");
        assert!(cx.debug_bounds("space-row-inv").is_some());
        let (trees, lists) = (recorder.trees_read(), recorder.projects_listed());
        for _ in 0..FRAMES {
            redraw(&sidebar, cx);
        }
        assert_eq!(recorder.trees_read(), trees, "the cached trees are drawn");
        assert_eq!(recorder.projects_listed() - lists, FRAMES);
    }

    #[gpui::test]
    fn new_space_starts_the_create_flow(cx: &mut TestAppContext) {
        for data in [DemoShell::rich(), DemoShell::empty()] {
            let (_, sidebar, cx) = open(&mut *cx, data);
            press(cx, "space-button");
            press(cx, "space-list-new");
            assert!(sidebar.read_with(cx, |this, _| this.space.is_some()));
            assert_eq!(shown(cx), (false, true));
        }
    }
}

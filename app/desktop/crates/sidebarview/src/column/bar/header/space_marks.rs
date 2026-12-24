use gpui::{
    AnyElement, Context, Div, ElementId, InteractiveElement, IntoElement, MouseButton,
    ParentElement, SharedString, Stateful, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::Project;
use ui::{ClickTarget as _, HoverFill, Palette, Surface, Theme, Tooltip, radius};

use crate::column::mark::{SPACE_TILE, mark_view};
use crate::sidebar::Sidebar;

const SIZE: f32 = 26.0;
const MARGIN: f32 = 6.0;
const IDLE_ALPHA: f32 = 0.8;

impl Sidebar {
    pub(super) fn space_marks(
        &self,
        spaces: &[Project],
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Stateful<Div> {
        let palette = &Theme::of(window, cx).palette(Surface::Chrome);
        let active = self.data.active_project();
        let marks: Vec<AnyElement> = spaces
            .iter()
            .filter(|project| Some(&project.id) != active.as_ref())
            .map(|project| Self::space_mark(project, palette, (window, cx)))
            .collect();
        div()
            .id("space-marks")
            .debug_selector(|| "space-marks".into())
            .flex()
            .min_w_0()
            .h(px(SIZE))
            .mx(px(MARGIN))
            .overflow_x_scroll()
            .track_scroll(&self.scrolls.marks)
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .children(marks)
    }

    fn space_mark(
        project: &Project,
        palette: &Palette,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let group = SharedString::from(format!("space-quick-{}", project.id.as_str()));
        let fill = palette.sidebar_element_hover();
        let tile = HoverFill::new(ElementId::from(group.clone()), fill)
            .apply(mark_frame(project, &group, palette), (window, &mut **cx));
        let picked = project.id.clone();
        let button = tile
            .click_target()
            .on_click(cx.listener(move |this, _, window, cx| {
                this.pick_space(picked.clone(), window, cx);
            }));
        let id = ElementId::from(SharedString::from(format!("tip-{group}")));
        Tooltip::new(id, project.name.clone(), button).into_any_element()
    }
}

fn mark_frame(
    project: &Project,
    group: &SharedString,
    palette: &Palette,
) -> Div {
    let tile = div()
        .opacity(IDLE_ALPHA)
        .group_hover(group.clone(), |style| style.opacity(1.0))
        .child(mark_view(&project.mark, px(SPACE_TILE), palette));
    let selector = group.clone();
    div()
        .debug_selector(move || selector.to_string())
        .group(group.clone())
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(SIZE))
        .rounded(radius::MD)
        .cursor_pointer()
        .child(tile)
}

#[cfg(test)]
mod tests {
    use gpui::{
        Bounds, Entity, Pixels, Point, ScrollDelta, ScrollEvent, TouchPhase, VisualTestContext,
        point,
    };
    use sidebar::DockSide;
    use ui::Motion;

    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{Recorder, press};

    const NARROWEST: u16 = 250;
    const WIDEST: u16 = 640;
    const EDGE: f32 = 8.0;
    const SNAP: f32 = 0.5;
    const NAMED: &str = "crowbar-site";
    const LONG: &str = "an-extraordinarily-long-space-name";
    const LENT: [&str; 5] = ["one", "two", "three", "four", "five"];
    fn bounds(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) -> Bounds<Pixels> {
        cx.debug_bounds(selector).expect(selector)
    }

    fn crowded(
        recorder: &Recorder,
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        current: &str,
    ) {
        for space in LENT.into_iter().chain([current]) {
            recorder.lend("local", space);
        }
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
        let picked = Command::SelectProject(ProjectId::from(current));
        sidebar.update(cx, |this, cx| this.send(picked, cx));
        cx.run_until_parked();
    }

    fn widen(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
        width: u16,
    ) {
        sidebar.update(cx, |this, cx| {
            this.panel.commit(f32::from(width));
            cx.notify();
        });
        cx.run_until_parked();
    }

    fn scroll_to_end(cx: &mut VisualTestContext) {
        let at = bounds(cx, "space-marks").center();
        cx.simulate_event(ScrollEvent {
            position: at,
            delta: ScrollDelta::Pixels(point(px(0.0), px(-5000.0))),
            ..ScrollEvent::default()
        });
        cx.run_until_parked();
    }

    #[gpui::test]
    fn spaces_that_do_not_fit_are_reached_by_scrolling_the_marks(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        crowded(&recorder, &sidebar, cx, NAMED);
        widen(&sidebar, cx, NARROWEST);
        let room = bounds(cx, "space-marks");
        let last = "space-quick-five";
        assert!(bounds(cx, last).left() >= room.right(), "out of view");
        scroll_to_end(cx);
        let shown = bounds(cx, last);
        assert!(
            shown.right() <= room.right() + px(SNAP),
            "{shown:?} {room:?}"
        );
        assert!(shown.left() >= room.left(), "{shown:?} {room:?}");
    }

    fn swipe(
        cx: &mut VisualTestContext,
        position: Point<Pixels>,
        (touch_phase, dx): (TouchPhase, f32),
    ) {
        cx.simulate_event(ScrollEvent {
            position,
            delta: ScrollDelta::Pixels(point(px(dx), px(0.0))),
            touch_phase,
            ..ScrollEvent::default()
        });
        cx.run_until_parked();
    }

    #[gpui::test]
    fn a_sideways_trackpad_swipe_over_the_marks_scrolls_them_and_keeps_the_space(
        cx: &mut TestAppContext
    ) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        crowded(&recorder, &sidebar, cx, NAMED);
        widen(&sidebar, cx, NARROWEST);
        let before = bounds(cx, "space-quick-five").left();
        let position = bounds(cx, "space-marks").center();
        swipe(cx, position, (TouchPhase::Started, -20.0));
        swipe(cx, position, (TouchPhase::Moved, -300.0));
        assert!(bounds(cx, "space-quick-five").left() < before, "scrolled");
        let active = sidebar.read_with(cx, |this, _| this.data.active_project());
        assert_eq!(active, Some(ProjectId::from(NAMED)));
    }

    #[gpui::test]
    fn the_current_name_stays_whole_and_the_marks_give_way(cx: &mut TestAppContext) {
        for side in [DockSide::Left, DockSide::Right] {
            let (recorder, sidebar, cx) = open(&mut *cx, DemoShell::rich());
            crowded(&recorder, &sidebar, cx, NAMED);
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            widen(&sidebar, cx, WIDEST);
            let natural = bounds(cx, "space-button").size.width;
            widen(&sidebar, cx, NARROWEST);
            assert_eq!(bounds(cx, "space-button").size.width, natural, "{side:?}");
            press(cx, "space-button");
            assert_eq!(bounds(cx, "space-button").size.width, natural, "{side:?}");
        }
    }

    #[gpui::test]
    fn a_name_longer_than_the_header_ends_inside_it(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        crowded(&recorder, &sidebar, cx, LONG);
        widen(&sidebar, cx, NARROWEST);
        for side in [DockSide::Left, DockSide::Right] {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            cx.run_until_parked();
            let header = bounds(cx, "sidebar-header");
            let button = bounds(cx, "space-button");
            assert!(button.right() <= header.right() - px(EDGE), "{side:?}");
            assert!(button.left() >= header.left() + px(EDGE), "{side:?}");
        }
    }
}

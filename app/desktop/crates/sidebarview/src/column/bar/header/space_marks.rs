use gpui::{
    AnyElement, Context, Div, ElementId, InteractiveElement, IntoElement, MouseButton,
    ParentElement, ScrollHandle, SharedString, Stateful, StatefulInteractiveElement, Styled,
    Window, div, px,
};
use sidebar::{Attention, Project};
use ui::{ClickTarget as _, HoverFill, Palette, Surface, Theme, Tooltip, radius};

use crate::column::bar::header::mark_strip::{MarkStrip, tiles};
use crate::column::mark::{SPACE_TILE, mark_view};
use crate::panels::attention_dot;
use crate::sidebar::Sidebar;

const SIZE: f32 = 26.0;
const MARGIN: f32 = 6.0;
const IDLE_ALPHA: f32 = 0.8;
const YIELDS_FIRST: f32 = 10_000.0;

pub(super) fn reach(
    room: f32,
    scroll: &ScrollHandle,
) -> usize {
    let scrolled = -f32::from(scroll.offset().x);
    tiles((scrolled + room) / SIZE) + 2
}

impl Sidebar {
    pub(super) fn space_marks(
        &mut self,
        (spaces, total): (&[Project], usize),
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> Stateful<Div> {
        let palette = Theme::of(window, cx).palette(Surface::Chrome);
        let active = self.data.active_project();
        let others: Vec<(Project, Attention)> = spaces
            .iter()
            .filter(|project| Some(&project.id) != active.as_ref())
            .map(|project| (project.clone(), self.space_attention(project)))
            .collect();
        let count = total.saturating_sub(usize::from(active.is_some()));
        let build = cx.processor(move |_, index: usize, window, cx| {
            Self::mark_at(others.get(index), &palette, (window, cx))
        });
        let kept = SIZE * f32::from(count > 0);
        div()
            .id("space-marks")
            .debug_selector(|| "space-marks".into())
            .flex()
            .min_w(px(kept))
            .flex_shrink(YIELDS_FIRST)
            .h(px(SIZE))
            .mx(px(MARGIN))
            .overflow_x_scroll()
            .track_scroll(&self.scrolls.marks)
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .child(MarkStrip::new(SIZE, count, build))
    }

    fn mark_at(
        project: Option<&(Project, Attention)>,
        palette: &Palette,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        match project {
            Some(space) => Self::space_mark(space, palette, (window, cx)),
            None => div().into_any_element(),
        }
    }

    fn space_mark(
        space: &(Project, Attention),
        palette: &Palette,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let (project, inside) = space;
        let group = SharedString::from(format!("space-quick-{}", project.id.as_str()));
        let fill = palette.sidebar_element_hover();
        let frame = mark_frame(project, &group, palette).children(corner_dot(*inside, palette));
        let tile =
            HoverFill::new(ElementId::from(group.clone()), fill).apply(frame, (window, &mut **cx));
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
        .relative()
        .flex()
        .flex_none()
        .items_center()
        .justify_center()
        .size(px(SIZE))
        .rounded(radius::MD)
        .cursor_pointer()
        .child(tile)
}

fn corner_dot(
    inside: Attention,
    palette: &Palette,
) -> Option<Div> {
    let dot = attention_dot(inside, palette)?;
    Some(dot.absolute().top_0().right_0())
}

#[cfg(test)]
mod tests {
    use gpui::{
        Bounds, Entity, Pixels, Point, ScrollDelta, ScrollEvent, TouchPhase, VisualTestContext,
        point,
    };
    use sidebar::{Attention, DockSide, Row, RowKind};
    use ui::Motion;

    use super::SIZE;
    use crate::column::bar::header::mark_strip::tiles;
    use crate::sidebar::Sidebar;
    use crate::test_support::prelude::*;
    use crate::test_support::{Recorder, press};

    const NARROWEST: u16 = 250;
    const SNUG: u16 = 300;
    const WIDER: u16 = 420;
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

    const BULK: usize = 500;

    fn bulk_names() -> Vec<&'static str> {
        (0..BULK)
            .map(|at| &*Box::leak(format!("space-quick-bulk-{at}").into_boxed_str()))
            .collect()
    }

    fn built(
        cx: &mut VisualTestContext,
        names: &[&'static str],
    ) -> usize {
        let drawn = names.iter().filter(|name| cx.debug_bounds(name).is_some());
        drawn.count()
    }

    fn whole_marks(
        cx: &mut VisualTestContext,
        names: &[&'static str],
        width: u16,
    ) -> usize {
        let room = bounds(cx, "space-marks");
        let drawn: Vec<Bounds<Pixels>> = names
            .iter()
            .filter_map(|name| cx.debug_bounds(name))
            .collect();
        for mark in &drawn {
            let whole = mark.left() >= room.left() && mark.right() <= room.right();
            assert!(whole, "{width}: a mark is cut, {mark:?} in {room:?}");
        }
        drawn.len()
    }

    fn fitting(cx: &mut VisualTestContext) -> usize {
        tiles(f32::from(bounds(cx, "space-marks").size.width) / SIZE)
    }

    #[gpui::test]
    fn another_space_wears_a_dot_for_the_worst_of_what_is_in_it(cx: &mut TestAppContext) {
        let cases = [
            (Attention::Quiet, None),
            (Attention::Waiting, Some("attention-waiting")),
            (Attention::Failed, Some("attention-failed")),
        ];
        for (attention, shown) in cases {
            let cx = filled(&mut *cx, attention);
            let drawn = ["attention-waiting", "attention-failed"]
                .into_iter()
                .find(|dot| cx.debug_bounds(dot).is_some());
            assert_eq!(drawn, shown, "{attention:?}");
        }
    }

    fn filled(
        cx: &mut TestAppContext,
        attention: Attention,
    ) -> &mut VisualTestContext {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let mut row = Row::new("r", RowKind::Folder, 0, "run");
        row.attention = attention;
        recorder.fill("website", vec![row]);
        sidebar.update(cx, |this, cx| {
            this.listed.clear();
            cx.notify();
        });
        cx.run_until_parked();
        cx
    }

    #[gpui::test]
    fn a_crowded_header_builds_only_the_marks_in_view(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        for at in 0..BULK {
            recorder.lend("local", &format!("bulk-{at}"));
        }
        let names = bulk_names();
        for width in [NARROWEST, 294, WIDEST] {
            widen(&sidebar, cx, width);
            let fits = fitting(cx);
            assert!(built(cx, &names) <= fits, "{width}: {fits} fit");
        }
        scroll_to_end(cx);
        scroll_to_end(cx);
        assert!(whole_marks(cx, &names, WIDEST) > 0, "the far end is built");
        assert!(cx.debug_bounds(names[0]).is_none(), "and the start is not");
    }

    const EVERY: [&str; 8] = [
        "space-quick-inv",
        "space-quick-website",
        "space-quick-api",
        "space-quick-one",
        "space-quick-two",
        "space-quick-three",
        "space-quick-four",
        "space-quick-five",
    ];

    fn sweep(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) {
        for width in NARROWEST..=WIDER {
            widen(sidebar, cx, width);
            let fits = fitting(cx).min(EVERY.len());
            assert!(fits > 0, "{width}: every other space is out of reach");
            assert_eq!(whole_marks(cx, &EVERY, width), fits, "{width}");
        }
    }

    #[gpui::test]
    fn only_whole_marks_show_when_the_header_runs_out_of_room(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        crowded(&recorder, &sidebar, cx, LONG);
        for side in [DockSide::Left, DockSide::Right] {
            sidebar.update(cx, |this, cx| this.dock_to(side, cx));
            sweep(&sidebar, cx);
        }
    }

    #[gpui::test]
    fn spaces_that_do_not_fit_are_reached_by_scrolling_the_marks(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        crowded(&recorder, &sidebar, cx, NAMED);
        widen(&sidebar, cx, NARROWEST);
        let last = "space-quick-five";
        assert_eq!(cx.debug_bounds(last), None, "out of view");
        scroll_to_end(cx);
        let room = bounds(cx, "space-marks");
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
        assert_eq!(cx.debug_bounds("space-quick-five"), None, "out of view");
        let position = bounds(cx, "space-marks").center();
        swipe(cx, position, (TouchPhase::Started, -20.0));
        swipe(cx, position, (TouchPhase::Moved, -300.0));
        assert!(cx.debug_bounds("space-quick-five").is_some(), "scrolled");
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
            assert_eq!(built(cx, &EVERY), EVERY.len(), "{side:?}");
            widen(&sidebar, cx, SNUG);
            assert_eq!(bounds(cx, "space-button").size.width, natural, "{side:?}");
            assert!(built(cx, &EVERY) < EVERY.len(), "{side:?}: they give way");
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

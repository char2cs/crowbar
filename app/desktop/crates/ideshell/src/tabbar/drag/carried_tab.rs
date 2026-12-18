use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnimationExt as _, AnyElement, App, Div, ElementId, Entity, InteractiveElement, IntoElement,
    MouseButton, Pixels, RenderOnce, SharedString, Stateful, Styled, Window,
};
use std::rc::Rc;
use std::time::Duration;

use ui::{CubicBezier, Motion};

use crate::tabbar::action::tab_action::TabAction;
use crate::tabbar::drag::strip_drag::StripDrag;
use crate::tabbar::drag::strip_seat::StripSeat;
use crate::tabbar::strip::strip_state::StripState;
use crate::tabbar::tab::strip_tab::StripTab;

const LIFTED_OPACITY: f32 = 0.4;
const SLIDE: Duration = Duration::from_millis(250);

#[derive(IntoElement)]
pub(crate) struct CarriedTab {
    pub(crate) tab: StripTab,
    pub(crate) seat: StripSeat,
}

impl CarriedTab {
    pub(crate) fn seated(
        tabs: Vec<StripTab>,
        strip: &Entity<StripState>,
        cx: &App,
    ) -> Vec<Self> {
        let count = tabs.len();
        let drag = strip.read(cx).drag.as_ref();
        let order = drag.map_or_else(|| (0..count).collect(), |drag| drag.order(count));
        let slides = drag
            .filter(|drag| drag.armed())
            .map_or_default(StripDrag::slides);
        let mut unseated: Vec<Option<StripTab>> = tabs.into_iter().map(Some).collect();
        order
            .into_iter()
            .filter_map(|index| Some((index, unseated.get_mut(index)?.take()?)))
            .map(|(index, tab)| Self::at(tab, (index, count), slides.get(index).copied(), strip))
            .collect()
    }

    fn at(
        tab: StripTab,
        place: (usize, usize),
        slide: Option<(usize, Pixels)>,
        strip: &Entity<StripState>,
    ) -> Self {
        let seat = StripSeat {
            pane: tab.pane.clone(),
            index: place.0,
            tabs: place.1,
            slide,
            strip: strip.clone(),
        };
        Self { tab, seat }
    }
}

impl RenderOnce for CarriedTab {
    fn render(
        self,
        _window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let Self { tab, seat } = self;
        let drag = seat.strip.read(cx).drag.as_ref();
        let lifted = drag.is_some_and(|drag| drag.lifts(seat.index));
        let slide = seat.slide;
        let key = SharedString::from(format!("strip-slide-{}", seat.pane.as_str()));
        let select = Rc::clone(&tab.actions.select);
        let element = tab
            .element(cx, move |frame| wire(frame, seat, select))
            .when(lifted, |tab| tab.opacity(LIFTED_OPACITY));
        match slide {
            Some((seat, offset)) => sliding(element, ((key, seat).into(), offset), cx),
            None => element.into_any_element(),
        }
    }
}

fn sliding(
    element: Div,
    (id, offset): (ElementId, Pixels),
    cx: &App,
) -> AnyElement {
    let animation = Motion::of(cx).animation(SLIDE, CubicBezier::EASE);
    element
        .relative()
        .with_animation(id, animation, move |tab, done| {
            tab.left(offset * (1.0 - done))
        })
        .into_any_element()
}

fn wire(
    frame: Stateful<Div>,
    seat: StripSeat,
    select: TabAction,
) -> Stateful<Div> {
    frame.on_mouse_down(MouseButton::Left, move |event, _, cx| {
        let held = ((seat.pane.clone(), seat.index), seat.tabs);
        let select = Rc::clone(&select);
        seat.strip
            .update(cx, |state, _| state.begin(held, event.position, select));
    })
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use std::cell::Cell;

    use gpui::{
        AppContext as _, Context, Entity, Modifiers, ParentElement as _, Render, TestAppContext,
        div, px,
    };
    use protocol::PaneId;

    use super::*;
    use crate::tabbar::action::tab_action::TabAction;
    use crate::tabbar::action::tab_actions::TabActions;

    use crate::tabbar::look::tab_look::TabLook;
    use crate::tabbar::tab::end::tab_end::TabEnd;
    use crate::tabbar::tab::tab_state::TabState;
    use crate::test_support::dragged;
    use crate::test_support::strip_host::{Asked, CHOSEN, Moves, Narrow, opened_with, themed};

    fn tab(name: &str) -> StripTab {
        let nothing: TabAction = Rc::new(|_, _| {});
        let actions = TabActions {
            select: Rc::clone(&nothing),
            close: Rc::clone(&nothing),
            remove: nothing,
            keep: None,
        };
        StripTab {
            pane: PaneId::new(name).expect("id"),
            look: TabLook::plain(name.to_owned()),
            state: TabState::Idle,
            end: TabEnd::Close,
            menu: Rc::new(|_| Rc::from(Vec::new())),
            actions,
            ringed: false,
        }
    }

    fn seated_order(
        cx: &mut TestAppContext,
        drag: Option<StripDrag>,
    ) -> Vec<String> {
        let strip = cx.update(|cx| cx.new(StripState::new));
        strip.update(cx, |state, _| state.drag = drag);
        let tabs: Vec<StripTab> = ["a", "b", "c"].map(tab).into_iter().collect();
        let seated = cx.update(|cx| CarriedTab::seated(tabs, &strip, cx));
        seated
            .iter()
            .map(|carried| carried.seat.pane.as_str().to_owned())
            .collect()
    }

    #[gpui::test]
    fn the_bar_seats_its_tabs_in_the_order_a_lifted_tab_would_leave(cx: &mut TestAppContext) {
        let unmoved = ["a", "b", "c"];
        let cases = [
            ("no drag", None, unmoved),
            (
                "a press that has not lifted",
                Some(dragged(0, &[4.0])),
                unmoved,
            ),
            (
                "lifted past the last tab",
                Some(dragged(0, &[6.0, 260.0])),
                ["b", "c", "a"],
            ),
        ];
        for (name, drag, expected) in cases {
            assert_eq!(seated_order(cx, drag), expected, "{name}");
        }
    }

    fn dragging(
        cx: &mut TestAppContext,
        steps: &[f32],
    ) -> Vec<(String, usize)> {
        let moves = Moves::default();
        let cx = opened_with(cx, (3, 0, 1200.0), Rc::clone(&moves));
        let start = cx
            .debug_bounds("strip-tab-frame-t0")
            .unwrap_or_default()
            .center();
        let left = MouseButton::Left;
        let at = |step: f32| gpui::point(start.x + px(step), start.y);
        cx.simulate_mouse_down(start, left, Modifiers::none());
        for step in steps {
            cx.simulate_mouse_move(at(*step), Some(left), Modifiers::none());
        }
        let end = steps.last().copied().unwrap_or_default();
        cx.simulate_mouse_up(at(end), left, Modifiers::none());
        moves.take()
    }

    type Case = (&'static str, &'static [f32], Vec<(String, usize)>);

    #[gpui::test]
    fn a_tab_dragged_along_its_bar_is_chosen_then_lands_on_the_closest_slot(
        cx: &mut TestAppContext
    ) {
        let past_both = vec![("t0".to_owned(), CHOSEN), ("t0".to_owned(), 2)];
        let cases: [Case; 4] = [
            ("past t1 and t2", &[210.0, 420.0], past_both.clone()),
            (
                "one fast move over t1, never hovering it",
                &[3.0, 420.0],
                past_both.clone(),
            ),
            ("a single jump past both", &[420.0], past_both),
            (
                "less than six pixels is a click: chosen on release",
                &[2.0, 4.0],
                vec![("t0".to_owned(), CHOSEN)],
            ),
        ];
        for (name, steps, expected) in cases {
            assert_eq!(dragging(cx, steps), expected, "{name}");
        }
    }

    #[derive(Debug, Clone, Copy, PartialEq)]
    enum Mouse {
        Up,
        Down,
    }

    fn desktop_drop_over(
        cx: &mut TestAppContext,
        (mouse, onto): (Mouse, &'static str),
    ) -> Vec<(String, usize)> {
        let moves = Moves::default();
        let cx = opened_with(cx, (3, 0, 1200.0), Rc::clone(&moves));
        let mut centre = |frame| cx.debug_bounds(frame).unwrap_or_default().center();
        let (first, last) = (centre("strip-tab-frame-t0"), centre(onto));
        if mouse == Mouse::Down {
            cx.simulate_mouse_down(first, MouseButton::Left, Modifiers::none());
        }
        let paths = gpui::ExternalPaths(vec!["/Users/me/folder".into()].into());
        let entered = gpui::FileDropEvent::Entered {
            position: first + gpui::point(px(1.0), px(0.0)),
            paths,
        };
        cx.simulate_event(entered);
        cx.simulate_event(gpui::FileDropEvent::Pending { position: last });
        cx.simulate_event(gpui::FileDropEvent::Submit { position: last });
        cx.run_until_parked();
        moves.take()
    }

    #[gpui::test]
    fn a_desktop_drop_over_the_strip_neither_chooses_nor_moves_a_tab(cx: &mut TestAppContext) {
        let (far, own) = ("strip-tab-frame-t2", "strip-tab-frame-t0");
        let cases = [
            (Mouse::Up, far),
            (Mouse::Up, own),
            (Mouse::Down, far),
            (Mouse::Down, own),
        ];
        for case in cases {
            let moved = desktop_drop_over(cx, case);
            assert_eq!(moved, [], "pressed on t0 and dropped onto: {case:?}");
        }
    }

    fn left_of(
        cx: &mut gpui::VisualTestContext,
        frame: &'static str,
    ) -> f32 {
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        f32::from(cx.debug_bounds(frame).unwrap_or_default().left())
    }

    #[gpui::test]
    fn a_passed_neighbour_slides_into_the_freed_slot_over_a_quarter_second(
        cx: &mut TestAppContext
    ) {
        let cx = opened_with(cx, (3, 0, 1200.0), Moves::default());
        let (first, second) = (
            left_of(cx, "strip-tab-frame-t0"),
            left_of(cx, "strip-tab-frame-t1"),
        );
        let lifted = cx.debug_bounds("strip-tab-frame-t0").unwrap_or_default();
        let left = MouseButton::Left;
        let at = |x: f32| gpui::point(lifted.center().x + px(x), lifted.center().y);
        cx.simulate_mouse_down(at(0.0), left, Modifiers::none());
        cx.simulate_mouse_move(at(10.0), Some(left), Modifiers::none());
        cx.simulate_mouse_move(at(second - first + 2.0), Some(left), Modifiers::none());
        let mut seen = vec![left_of(cx, "strip-tab-frame-t1")];
        for step in [125, 125] {
            cx.executor().advance_clock(Duration::from_millis(step));
            seen.push(left_of(cx, "strip-tab-frame-t1"));
        }
        cx.simulate_mouse_up(at(second - first + 2.0), left, Modifiers::none());
        let (start, mid, end) = (seen[0], seen[1], seen[2]);
        assert!(
            (start - second).abs() < 1.0,
            "starts where it was: {seen:?}"
        );
        assert!(
            first < mid && mid < second,
            "on its way at 125 ms: {seen:?}"
        );
        assert!(
            (end - first).abs() < 1.0,
            "in the freed slot at 250 ms: {seen:?}"
        );
    }

    #[gpui::test]
    fn a_lifted_tab_floats_as_itself_under_the_point_it_was_grabbed_by(cx: &mut TestAppContext) {
        let cx = opened_with(cx, (1, 0, 1200.0), Moves::default());
        let tab = cx.debug_bounds("strip-tab-frame-t0").unwrap_or_default();
        let left = MouseButton::Left;
        let shift = gpui::point(px(40.0), px(80.0));
        cx.simulate_mouse_down(tab.center(), left, Modifiers::none());
        cx.simulate_mouse_move(tab.center() + shift, Some(left), Modifiers::none());
        cx.run_until_parked();
        let ghost = cx.debug_bounds("strip-tab-frame-lifted");

        cx.simulate_mouse_up(tab.center() + shift, left, Modifiers::none());
        cx.run_until_parked();
        let ghost = ghost.unwrap_or_default();
        let off = ghost.origin - (tab.origin + shift);
        assert_eq!(ghost.size, tab.size, "the tab's own size");
        assert!(
            off.x.abs() <= px(0.5) && off.y.abs() <= px(0.5),
            "carried by the pointer, off by {off:?}"
        );
        let landed = cx.debug_bounds("strip-tab-frame-lifted");
        assert_eq!(landed, None, "gone once released");
    }

    struct Counted(Rc<Cell<usize>>);

    impl Render for Counted {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            self.0.set(self.0.get() + 1);
            div()
        }
    }

    struct Beside {
        strip: Entity<Narrow>,
        other: Entity<Counted>,
    }

    impl Render for Beside {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let other = gpui::AnyView::from(self.other.clone());
            let filling = gpui::StyleRefinement::default().size_full();
            div()
                .size_full()
                .child(self.strip.clone())
                .child(other.cached(filling))
        }
    }

    #[gpui::test]
    fn dragging_a_tab_redraws_the_strip_and_not_the_rest_of_the_window(cx: &mut TestAppContext) {
        themed(cx);
        let renders = Rc::new(Cell::new(0));
        let counted = Rc::clone(&renders);
        let shape = (3, 0, 1200.0);
        let (_, cx) = cx.add_window_view(move |_, cx| Beside {
            strip: cx.new(|_| Narrow::new(shape, (Moves::default(), Asked::default()))),
            other: cx.new(|_| Counted(counted)),
        });
        cx.run_until_parked();
        let tab = cx.debug_bounds("strip-tab-frame-t0").unwrap_or_default();
        let left = MouseButton::Left;
        cx.simulate_mouse_down(tab.center(), left, Modifiers::none());
        cx.simulate_mouse_move(
            tab.center() + gpui::point(px(10.0), px(0.0)),
            Some(left),
            Modifiers::none(),
        );
        cx.run_until_parked();
        let lifted = renders.get();
        for step in 1..=20_u8 {
            let at = tab.center() + gpui::point(px(10.0 + f32::from(step)), px(0.0));
            cx.simulate_mouse_move(at, Some(left), Modifiers::none());
            cx.run_until_parked();
        }
        let moved = renders.get() - lifted;
        cx.simulate_mouse_up(tab.center(), left, Modifiers::none());
        assert_eq!(
            moved, 0,
            "twenty moves of a lifted tab redrew the rest {moved} times"
        );
    }
}

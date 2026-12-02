use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnimationExt as _, AnyElement, App, AppContext as _, Div, ElementId, Entity,
    InteractiveElement, IntoElement, MouseDownEvent, Pixels, RenderOnce, SharedString, Stateful,
    StatefulInteractiveElement, Styled, Window,
};
use std::rc::Rc;
use std::time::Duration;

use ui::{CubicBezier, Motion, TabPreview};

use crate::tabbar::drag::strip_drag::StripDrag;
use crate::tabbar::drag::strip_seat::StripSeat;
use crate::tabbar::drag::tab_drag::TabDrag;
use crate::tabbar::drag::tab_ghost::TabGhost;
use crate::tabbar::strip_state::StripState;
use crate::tabbar::tab::strip_tab::StripTab;
use crate::tabbar::tab_action::TabAction;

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
        let picked = (tab.look.drag_preview(), Rc::clone(&tab.actions.select));
        let element = tab
            .element(cx, move |frame| wire(frame, seat, picked))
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
    picked: (TabPreview, TabAction),
) -> Stateful<Div> {
    let pressing = seat.strip.clone();
    frame
        .capture_any_mouse_down(move |event, _, cx| press(&pressing, event, cx))
        .on_drag(key_of(&seat), move |_, _, _, cx| {
            lift(&seat, picked.clone(), cx)
        })
}

fn key_of(seat: &StripSeat) -> TabDrag {
    TabDrag {
        strip: seat.strip.entity_id(),
    }
}

fn press(
    strip: &Entity<StripState>,
    event: &MouseDownEvent,
    cx: &mut App,
) {
    strip.update(cx, |state, _| state.pressed = event.position);
}

fn lift(
    seat: &StripSeat,
    (preview, select): (TabPreview, TabAction),
    cx: &mut App,
) -> Entity<TabGhost> {
    let tab = (seat.pane.clone(), seat.index);
    seat.strip.update(cx, |state, _| {
        state.begin(tab, seat.tabs);
        state.chosen = Some(select);
    });
    let width = seat.strip.read(cx).tab_width((seat.index, seat.tabs));
    let preview = match width {
        Some(width) => preview.wide(width),
        None => preview,
    };
    let pill = cx.new(|_| preview);
    let strip = seat.strip.clone();
    cx.new(|_| TabGhost { pill, strip })
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::TestAppContext;
    use protocol::PaneId;

    use super::*;
    use crate::tabbar::tab_action::TabAction;
    use crate::tabbar::tab_actions::TabActions;

    const WIDE_PILL: f32 = 160.0;
    use crate::tabbar::look::tab_look::TabLook;
    use crate::tabbar::tab::tab_end::TabEnd;
    use crate::tabbar::tab::tab_state::TabState;
    use crate::test_support::dragged;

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
    fn a_lifted_tab_shows_develops_compact_preview(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).expect("ui init"));
        let strip = cx.update(|cx| cx.new(StripState::new));
        let seats = cx.update(|cx| CarriedTab::seated(vec![tab("a.rs")], &strip, cx));
        let seat = seats.into_iter().next().map(|carried| carried.seat);
        let seat = seat.expect("one seat");
        let select: TabAction = Rc::new(|_, _| {});
        let ghost = cx.update(|cx| lift(&seat, (TabPreview::new("a.rs"), select), cx));
        strip.update(cx, |state, _| state.drag = Some(dragged(0, &[8.0])));
        let (_, cx) = cx.add_window_view(move |_, _| GhostHost(ghost.clone()));
        let bounds = cx.debug_bounds("drag-ghost").unwrap_or_default();
        let (width, height) = (f32::from(bounds.size.width), f32::from(bounds.size.height));
        assert!(
            width > 0.0 && width < WIDE_PILL,
            "fits its name: {bounds:?}"
        );
        assert!(
            (26.0..=27.0).contains(&height),
            "an 11px line, py-1 and a 1px outline: {bounds:?}"
        );
    }

    struct GhostHost(Entity<TabGhost>);

    impl gpui::Render for GhostHost {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut gpui::Context<'_, Self>,
        ) -> impl IntoElement {
            gpui::ParentElement::child(gpui::div(), self.0.clone())
        }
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
}

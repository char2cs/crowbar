mod card_entrance;

use std::time::Instant;

use gpui::{
    AnyElement, App, BoxShadow, Div, ElementId, Hsla, InteractiveElement, IntoElement,
    ParentElement, RenderOnce, SharedString, Styled, Window, div, hsla, point, px,
};
use layout::Rect;
use protocol::PaneId;
use ui::{Motion, Palette, Surface, Theme};

use crate::geometry::pane_frame::PaneFrame;
use crate::layout_view::pane::ide_card::card_entrance::CardEntrance;
use crate::layout_view::pane::pane_ground::{ground, within};

const ENTER_SHIFT: f32 = 14.0;
const RING_SPREAD: f32 = 1.0;
const DROP_Y: f32 = 18.0;
const DROP_BLUR: f32 = 50.0;
const DROP_SPREAD: f32 = -16.0;
const DROP_ALPHA: f32 = 0.45;

#[derive(IntoElement)]
pub(crate) struct IdeCard {
    pub(crate) group: PaneId,
    pub(crate) card: Option<Rect>,
    pub(crate) frame: PaneFrame,
    pub(crate) parts: Vec<AnyElement>,
    pub(crate) now: Instant,
}

impl RenderOnce for IdeCard {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let progress = self.entered(window, cx);
        let palette = &Theme::of(cx).palette(Surface::Window);
        div()
            .absolute()
            .top_0()
            .left(px(ENTER_SHIFT * (1.0 - progress)))
            .size_full()
            .opacity(progress.clamp(0.0, 1.0))
            .children(self.card.map(|card| surface(card, &self.frame, palette)))
            .children(self.parts)
    }
}

impl IdeCard {
    fn entered(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) -> f32 {
        let (now, motion) = (self.now, Motion::of(cx));
        let group = SharedString::from(self.group.as_str().to_owned());
        let key = ElementId::from((ElementId::from(group), "ide-entrance"));
        let state = window.use_keyed_state(key, cx, |_, _| CardEntrance::default());
        if self.frame.hole.width <= 0.0 {
            return 1.0;
        }
        let entrance = state.update(cx, |entrance, _| {
            *entrance = entrance.follow(self.card, (now, motion));
            *entrance
        });
        if entrance.is_running(now, motion) {
            window.request_animation_frame();
        }
        entrance.progress(now, motion)
    }
}

fn surface(
    card: Rect,
    frame: &PaneFrame,
    palette: &Palette,
) -> Div {
    let held = within(card, frame.hole);
    let lift = (held != frame.hole).then(|| lift(palette.border()));
    ground((card, frame.card_corners(held)), palette.background())
        .debug_selector(|| "ide-card".into())
        .shadow(lift.unwrap_or_default())
}

fn lift(ring: Hsla) -> Vec<BoxShadow> {
    let layer = |color, (y, blur, spread)| BoxShadow {
        color,
        offset: point(px(0.0), px(y)),
        blur_radius: px(blur),
        spread_radius: px(spread),
        inset: false,
    };
    vec![
        layer(ring, (0.0, 0.0, RING_SPREAD)),
        layer(
            hsla(0.0, 0.0, 0.0, DROP_ALPHA),
            (DROP_Y, DROP_BLUR, DROP_SPREAD),
        ),
    ]
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, VisualTestContext, px};
    use ui::Motion;

    use crate::test_support::{Harness, layout_of, open, open_tab};

    const BAR: &str = "pane-part-tab-bar";

    fn left_of(cx: &mut VisualTestContext) -> f32 {
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        f32::from(cx.debug_bounds(BAR).expect("a tab bar").left())
    }

    fn offsets_while_entering(
        cx: &mut TestAppContext,
        motion: Motion,
    ) -> [f32; 3] {
        let mut layout = layout_of("a", &[]);
        let Harness {
            view, cx, clock, ..
        } = open(cx, &layout);
        cx.update(|_, cx| cx.set_global(motion));
        open_tab(&mut layout, "t1");
        view.update(cx, |view, cx| view.set_tab(layout.showing("").cloned(), cx));
        let seen = [0, 25, 225].map(|step| {
            clock.set(clock.get() + Duration::from_millis(step));
            left_of(cx)
        });
        seen.map(|left| left - seen[2])
    }

    #[gpui::test]
    fn an_opening_ide_slides_in_from_fourteen_pixels_over_a_quarter_second(
        cx: &mut TestAppContext
    ) {
        let [start, mid, end] = offsets_while_entering(cx, Motion::default());
        assert_eq!((start, end), (14.0, 0.0), "from 14 to rest");
        assert!(0.0 < mid && mid < 14.0, "on its way at 25 ms: {mid}");
    }

    #[gpui::test]
    fn under_reduced_motion_an_opening_ide_stands_still(cx: &mut TestAppContext) {
        assert_eq!(offsets_while_entering(cx, Motion::reduced()), [0.0; 3]);
    }

    #[gpui::test]
    fn an_ide_already_open_when_its_pane_is_drawn_rests_and_floats_on_a_card(
        cx: &mut TestAppContext
    ) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let Harness { cx, clock, .. } = open(cx, &layout);
        let first = left_of(cx);
        clock.set(clock.get() + Duration::from_secs(1));
        assert_eq!(left_of(cx), first, "no entrance");
        let card = cx.debug_bounds("ide-card").expect("a card");
        let bar = cx.debug_bounds(BAR).expect("a tab bar");
        let editor = cx.debug_bounds("pane-part-t1").expect("an editor");
        assert_eq!(card.origin, bar.origin, "the bar tops the card");
        assert_eq!(card.bottom(), editor.bottom(), "the editor ends it");
        let chat = cx.debug_bounds("pane-part-a").expect("a chat");
        assert_eq!(bar.top() - chat.top(), px(8.0), "inset from the pane's top");
    }
}

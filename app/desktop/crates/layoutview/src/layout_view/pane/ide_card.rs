use gpui::{
    AnyElement, App, BoxShadow, Div, Hsla, InteractiveElement, IntoElement, ParentElement,
    RenderOnce, Styled, Window, div, hsla, point, px,
};
use layout::Rect;
use ui::{Palette, Surface, Theme};

use crate::geometry::pane_frame::PaneFrame;
use crate::layout_view::pane::pane_ground::{ground, within};

const DROP_Y: f32 = 18.0;
const DROP_BLUR: f32 = 50.0;
const DROP_SPREAD: f32 = -16.0;
const DROP_ALPHA: f32 = 0.45;

#[derive(IntoElement)]
pub(crate) struct IdeCard {
    pub(crate) card: Option<Rect>,
    pub(crate) frame: PaneFrame,
    pub(crate) name: &'static str,
    pub(crate) parts: Vec<AnyElement>,
}

impl IdeCard {
    pub(crate) fn bare(
        (card, frame): (Option<Rect>, PaneFrame),
        name: &'static str,
    ) -> Self {
        Self {
            card,
            frame,
            name,
            parts: Vec::new(),
        }
    }
}

impl RenderOnce for IdeCard {
    fn render(
        self,
        _window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let palette = &Theme::of(cx).palette(Surface::Window);
        let ground = self
            .card
            .map(|card| surface((card, self.name), &self.frame, palette));
        div()
            .absolute()
            .top_0()
            .left_0()
            .size_full()
            .children(ground)
            .children(self.parts)
    }
}

fn surface(
    (card, name): (Rect, &'static str),
    frame: &PaneFrame,
    palette: &Palette,
) -> Div {
    let held = within(card, frame.hole);
    let lift = (held != frame.hole).then(|| lift(palette.border()));
    ground((card, frame.card_corners(held)), palette.background())
        .debug_selector(move || name.into())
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
        layer(ring, (0.0, 0.0, f32::from(ui::stroke::HAIRLINE))),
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

    use crate::test_support::{Harness, layout_of, open, open_tab};

    const BAR: &str = "pane-part-tab-bar";

    fn left_of(cx: &mut VisualTestContext) -> f32 {
        cx.update(|window, _| window.refresh());
        cx.run_until_parked();
        f32::from(cx.debug_bounds(BAR).expect("a tab bar").left())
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

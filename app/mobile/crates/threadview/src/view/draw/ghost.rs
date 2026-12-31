use gpui::{
    AnyElement, Context, InteractiveElement as _, IntoElement, ParentElement, Pixels, Point,
    Styled, div, px,
};
use sidebar::Row;
use ui::{Motion, shadow};

use crate::look::Look;
use crate::look::face::Face;
use crate::view::View;
use crate::view::act::hand::carrying::LIFT;

const HEIGHT: f32 = 50.0;
const WIDEST: f32 = 270.0;
const GAP: f32 = 12.0;
const CORNER: f32 = 15.0;
const DOT: f32 = 9.0;
const SHADE: f32 = 0.44;

impl View {
    pub(crate) fn ghost(
        &mut self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        if let Some(carried) = &self.carried {
            let dot = div().size(px(DOT)).flex_none().rounded_full();
            let dot = dot.bg(look.palette.destructive());
            let dot = carried.is_refused().then_some(dot);
            let ghost = floating(&carried.row, carried.at - LIFT, look);
            return Some(ghost.children(dot).into_any_element());
        }
        let flying = self.landing.as_ref()?;
        let Some(at) = flying.at(now, motion) else {
            self.landing = None;
            return None;
        };
        Some(floating(&flying.row, at, look).into_any_element())
    }
}

fn floating(
    row: &Row,
    at: Point<Pixels>,
    look: &Look,
) -> gpui::Div {
    div()
        .debug_selector(|| "ghost".into())
        .absolute()
        .left(at.x)
        .top(at.y)
        .h(look.points(HEIGHT))
        .max_w(look.points(WIDEST).min(px(look.width - GAP * 2.0)))
        .px(look.points(GAP))
        .gap(look.points(GAP))
        .flex()
        .items_center()
        .rounded(look.points(CORNER))
        .bg(look.palette.popover())
        .text_color(look.palette.foreground())
        .shadow(shadow::xl(SHADE))
        .children(Face::of(row).parts(look))
}

#[cfg(test)]
mod tests {
    use super::*;
    use gpui::TestAppContext;

    use std::time::Duration;

    use sheet::Phase;

    use crate::test_support::rows::thread;
    use crate::test_support::screen::{Screen, WIDTH};
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_row_flies_to_its_line_and_then_nothing_floats(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let floats = |screen: &mut Screen<'_>| {
            let held = |view: &View| view.carried.is_some() || view.landing.is_some();
            screen.view.update(screen.cx, |view, _| held(view))
        };
        let at = screen.part_of("row home locks", 0.5);
        screen.carry("row home locks", at, Phase::Began);
        assert!(floats(&mut screen));
        screen.carry("row home locks", at, Phase::Ended);
        assert!(floats(&mut screen));
        screen.wait(Duration::from_secs(1));
        assert!(!floats(&mut screen));
    }

    #[gpui::test]
    fn a_carried_row_is_never_wider_than_the_screen(cx: &mut TestAppContext) {
        let name = "a thread with a very long name that goes on and on".repeat(2);
        let rows = vec![thread("a", 0, &name)];
        let shell = Shell::new(vec![(project("here", "home"), rows)]);
        let mut screen = Screen::open(cx, shell);
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * 3.0)));
        screen.refresh();
        let at = screen.part_of("row home a", 0.5);
        screen.carry("row home a", at, Phase::Began);
        screen.draw();
        let ghost = screen.cx.debug_bounds("ghost").expect("the ghost");
        assert!(ghost.size.width <= px(WIDTH), "{ghost:?}");
    }
}

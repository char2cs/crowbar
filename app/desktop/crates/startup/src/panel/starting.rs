use std::time::Duration;

use gpui::{
    Animation, AnimationExt as _, AnyElement, App, InteractiveElement as _, IntoElement,
    ParentElement as _, Pixels, Styled as _, Window, div, px,
};
use ui::{Motion, SPRING, Surface, Theme, Wordmark};

const LOGO_WIDTH: Pixels = px(220.0);
const RISE: f32 = 14.0;
const DELAY: Duration = Duration::from_millis(150);
const ENTRANCE: Duration = Duration::from_millis(700);

fn entered(elapsed: f32) -> f32 {
    let waiting = DELAY.div_duration_f32(DELAY + ENTRANCE);
    SPRING.ease((elapsed - waiting) / (1.0 - waiting))
}

pub(crate) fn starting_logo(
    window: &Window,
    cx: &App,
) -> AnyElement {
    let ink = Theme::of(window, cx).palette(Surface::Window).foreground();
    let logo = div()
        .relative()
        .debug_selector(|| "startup-logo".into())
        .child(Wordmark::new(LOGO_WIDTH).color(ink));
    if Motion::of(cx).is_reduced() {
        return logo.into_any_element();
    }
    let entrance = Animation::new(DELAY + ENTRANCE).with_easing(entered);
    logo.with_animation("startup-logo-enter", entrance, |logo, shown| {
        logo.opacity(shown.min(1.0)).top(px(RISE * (1.0 - shown)))
    })
    .into_any_element()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_entrance_waits_150_ms_then_ends_in_place() {
        const CASES: &[(f32, f32)] = &[(0.0, 0.0), (150.0, 0.0), (850.0, 1.0)];
        for &(millis, shown) in CASES {
            let reached = entered(millis / 850.0);
            assert!((reached - shown).abs() < 1e-5, "{millis}: {reached}");
        }
    }
}

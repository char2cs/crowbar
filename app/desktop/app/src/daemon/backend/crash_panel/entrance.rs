use std::time::Duration;

use gpui::{Animation, AnimationExt as _, AnyElement, Div, IntoElement, Stateful, Styled, px};
use ui::{CubicBezier, Motion, SPRING};

const DIM_FADE: Duration = Duration::from_millis(250);
const ENTRANCE: Duration = Duration::from_millis(500);
const RISE: f32 = 14.0;

pub(super) fn rising(
    sheet: Div,
    motion: Motion,
) -> AnyElement {
    if motion.is_reduced() {
        return sheet.into_any_element();
    }
    let entrance = Animation::new(ENTRANCE).with_easing(|t| SPRING.ease(t));
    sheet
        .with_animation("daemon-crash-rise", entrance, |sheet, shown| {
            sheet.opacity(shown.min(1.0)).top(px(RISE * (1.0 - shown)))
        })
        .into_any_element()
}

pub(super) fn fading(
    dim: Stateful<Div>,
    motion: Motion,
) -> AnyElement {
    if motion.is_reduced() {
        return dim.into_any_element();
    }
    let fade = motion.animation(DIM_FADE, CubicBezier::EASE_OUT);
    dim.with_animation("daemon-crash-fade", fade, Styled::opacity)
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::{
        Context, InteractiveElement as _, ParentElement as _, Render, TestAppContext, Window, div,
    };

    use super::*;

    struct Shown(Motion);

    impl Render for Shown {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let sheet = div().h(px(10.0)).debug_selector(|| "rising".into());
            div().relative().child(rising(sheet.relative(), self.0))
        }
    }

    type Case = (fn() -> Motion, f32);

    const CASES: &[Case] = &[(Motion::default, RISE), (Motion::reduced, 0.0)];

    #[gpui::test]
    fn the_sheet_starts_below_its_place_unless_motion_is_reduced(cx: &mut TestAppContext) {
        for &(motion, below) in CASES {
            let (_, window) = cx.add_window_view(move |_, _| Shown(motion()));
            window.run_until_parked();
            let top = window.debug_bounds("rising").expect("drawn").top();
            assert!((f32::from(top) - below).abs() < 0.5, "{top:?}");
        }
    }
}

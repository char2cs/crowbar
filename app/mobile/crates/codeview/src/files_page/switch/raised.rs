use std::time::Duration;

use gpui::{
    BoxShadow, Context, Div, InteractiveElement as _, ParentElement as _, Styled as _, Window, div,
    point, px, relative,
};
use ui::{CubicBezier, Glide, Motion, Surface, Theme};

use crate::files_page::FilesPage;

pub(super) const AROUND: f32 = 3.0;
pub(super) const CORNERS: f32 = 12.0;
const SPAN: Duration = Duration::from_millis(200);
const SHADOW: (f32, f32, f32) = (1.0, 3.0, 0.14);

impl FilesPage {
    pub(super) fn raised(
        &mut self,
        (chosen, count): (usize, usize),
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Div {
        let (now, motion) = (cx.background_executor().now(), Motion::of(cx));
        let chosen = place_of(chosen);
        let glide = self
            .raised
            .get_or_insert_with(|| Glide::resting(chosen, SPAN, CubicBezier::DEFAULT));
        glide.go_to(chosen, now, motion);
        if glide.is_running(now, motion) {
            window.request_animation_frame();
        }
        let share = 1.0 / place_of(count);
        let ground = div()
            .debug_selector(|| "raised".to_owned())
            .absolute()
            .h_full()
            .left(relative(glide.value(now, motion) * share))
            .w(relative(share))
            .rounded(px(CORNERS))
            .bg(Theme::of(window, cx).palette(Surface::Window).card())
            .shadow(vec![shadow()]);
        div().absolute().inset(px(AROUND)).child(ground)
    }
}

fn shadow() -> BoxShadow {
    let (below, blur, strength) = SHADOW;
    BoxShadow {
        color: gpui::black().opacity(strength),
        offset: point(px(0.0), px(below)),
        blur_radius: px(blur),
        spread_radius: px(0.0),
        inset: false,
    }
}

fn place_of(nth: usize) -> f32 {
    f32::from(u16::try_from(nth).unwrap_or(u16::MAX))
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use ui::testing::shadow_cuts;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_shadow_of_the_raised_ground_runs_out(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.turn_to_files();
        let cuts = screen.cx.update(|window, _| shadow_cuts(window));
        assert!(!cuts.is_empty());
        assert!(cuts.iter().all(|cut| *cut == px(0.0)), "{cuts:?}");
    }

    #[gpui::test]
    fn the_raised_ground_slides_under_the_chosen_one(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.turn_to_files();
        let files = screen.frame_of("section files");
        let changes = screen.frame_of("section git.changes");
        assert_eq!(screen.drawn_at("raised"), (files.x, files.x + files.width));
        screen.press("section git.changes");
        screen.let_pass(Duration::from_millis(80));
        let (between, _) = screen.drawn_at("raised");
        assert!(files.x < between && between < changes.x, "{between}");
        screen.let_pass(Duration::from_millis(120));
        let (there, _) = screen.drawn_at("raised");
        assert!((there - changes.x).abs() < 0.5, "{there} of {changes:?}");
        screen.reduce_motion();
        screen.press("section files");
        screen.tick();
        assert!((screen.drawn_at("raised").0 - files.x).abs() < 0.5);
    }
}

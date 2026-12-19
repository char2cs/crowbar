use std::time::{Duration, Instant};

use gpui::{App, Entity, Window};
use gradient::SpaceTheme;
use themepicker::ThemePicker;
use ui::{CubicBezier, Glide, Motion};

use crate::shell::shell_view::drive::events::notice::first_run::first_run_stage::FirstRunStage;

const ARRIVAL: Duration = Duration::from_millis(450);
const EASE_OUT: CubicBezier = CubicBezier::new(0.0, 0.0, 0.58, 1.0);

pub(crate) struct FirstRunState {
    stage: Option<FirstRunStage>,
    arrival: Glide,
}

impl Default for FirstRunState {
    fn default() -> Self {
        Self {
            stage: None,
            arrival: Glide::resting(1.0, ARRIVAL, EASE_OUT),
        }
    }
}

impl FirstRunState {
    pub(crate) fn is_up(&self) -> bool {
        self.stage.is_some()
    }

    pub(crate) fn view(&self) -> Option<&Entity<oobe::View>> {
        self.stage.as_ref().map(|stage| &stage.view)
    }

    pub(crate) fn picker(&self) -> Option<&Entity<ThemePicker>> {
        self.stage.as_ref().map(|stage| &stage.editor.picker)
    }

    pub(super) fn picked_theme(
        &self,
        cx: &App,
    ) -> Option<SpaceTheme> {
        Some(self.picker()?.read(cx).theme().clone())
    }

    pub(crate) fn open(
        &mut self,
        stage: FirstRunStage,
    ) {
        self.stage = Some(stage);
    }

    pub(crate) fn close(
        &mut self,
        (now, motion): (Instant, Motion),
    ) -> Option<FirstRunStage> {
        let closed = self.stage.take()?;
        self.arrival.snap(0.0);
        self.arrival.go_to(1.0, now, motion);
        Some(closed)
    }

    pub(crate) fn shell_alpha(
        &self,
        window: &Window,
        cx: &App,
    ) -> f32 {
        let (now, motion) = (cx.background_executor().now(), Motion::of(cx));
        if self.arrival.is_running(now, motion) {
            window.request_animation_frame();
        }
        self.arrival.value(now, motion)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_shell_that_never_had_a_first_run_is_there_and_does_not_fade_in() {
        let now = Instant::now();
        let mut state = FirstRunState::default();
        assert!(!state.is_up() && state.view().is_none());
        assert!(state.close((now, Motion::default())).is_none());
        let shown = state.arrival.value(now, Motion::default());
        assert!((shown - 1.0).abs() < f32::EPSILON, "{shown}");
    }
}

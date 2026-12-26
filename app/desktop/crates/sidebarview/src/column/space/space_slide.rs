mod slide_run;
mod sliding;
mod space_blend;

pub use space_blend::SpaceBlend;

use std::time::Instant;

use sidebar::{Project, ProjectId, SlideDirection};
use ui::Motion;

use crate::column::space::space_slide::slide_run::SlideRun;

#[derive(Debug, Default)]
pub(crate) struct SpaceSlide {
    drawn: Option<ProjectId>,
    expected: Option<ProjectId>,
    run: Option<SlideRun>,
    moving: bool,
}

impl SpaceSlide {
    pub(crate) fn snap_to(
        &mut self,
        project: ProjectId,
    ) {
        self.run = None;
        self.expected = Some(project);
    }

    pub(crate) fn announce(
        &mut self,
        space: Option<ProjectId>,
    ) {
        self.expected = space;
    }

    pub(crate) fn hold(
        &mut self,
        ends: (ProjectId, ProjectId),
        direction: SlideDirection,
        progress: f32,
    ) {
        self.run = Some(SlideRun::held(ends, direction, progress));
    }

    pub(crate) fn release(
        &mut self,
        target: f32,
        at: (Instant, Motion),
    ) {
        let leaving = self.drawn.as_ref();
        let held = self.run.as_mut().filter(|run| Some(&run.from) == leaving);
        if let Some(run) = held {
            run.glide_to(target, at);
        }
    }

    fn follow(
        &mut self,
        active: Option<ProjectId>,
        projects: impl FnOnce() -> Vec<Project>,
        at: (Instant, Motion),
    ) {
        if active == self.drawn {
            return;
        }
        let from = std::mem::replace(&mut self.drawn, active);
        let expected = self.expected.take();
        if expected.is_some() && expected == self.drawn {
            return;
        }
        let ends = from.zip(self.drawn.clone());
        let ends = ends.filter(|_| !at.1.is_reduced());
        self.run = ends.and_then(|ends| SlideRun::between(ends, &projects(), at));
    }

    fn shown(
        &self,
        at: (Instant, Motion),
    ) -> Option<&SlideRun> {
        self.run.as_ref().filter(|run| !run.is_over(at))
    }

    fn is_moving(
        &self,
        at: (Instant, Motion),
    ) -> bool {
        self.run.as_ref().is_some_and(|run| run.is_moving(at))
    }

    fn wants_frame(
        &mut self,
        at: (Instant, Motion),
    ) -> bool {
        let moving = self.is_moving(at);
        std::mem::replace(&mut self.moving, moving) || moving
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{DemoShell, SpaceList as _};

    use super::*;

    type Case = (&'static str, Option<&'static str>, &'static str, bool);

    const CASES: &[Case] = &[
        ("a listed space", None, "website", true),
        (
            "the one a pick announced",
            Some("website"),
            "website",
            false,
        ),
        ("another than announced", Some("api"), "website", true),
        ("one the host does not list", None, "elsewhere", false),
    ];

    fn announce(
        slide: &mut SpaceSlide,
        space: Option<&str>,
    ) {
        if let Some(space) = space {
            slide.snap_to(space.into());
        }
    }

    #[test]
    fn a_held_slide_stays_without_moving_until_released() {
        let at = (Instant::now(), Motion::default());
        let mut slide = SpaceSlide::default();
        slide.follow(Some("inv".into()), || DemoShell::rich().projects(), at);
        let ends = ("inv".into(), "website".into());
        slide.hold(ends, SlideDirection::Forward, 0.3);
        assert!(slide.shown(at).is_some() && !slide.is_moving(at), "held");
        slide.release(0.0, at);
        assert!(slide.is_moving(at), "gliding back");
    }

    #[test]
    fn a_slide_asks_for_one_frame_past_its_end() {
        let start = Instant::now();
        let motion = Motion::default();
        let mut slide = SpaceSlide::default();
        let projects = || DemoShell::rich().projects();
        slide.follow(Some("inv".into()), projects, (start, motion));
        assert!(!slide.wants_frame((start, motion)), "at rest");
        slide.follow(Some("website".into()), projects, (start, motion));
        assert!(slide.wants_frame((start, motion)), "moving");
        let later = (start + std::time::Duration::from_secs(1), motion);
        assert!(slide.wants_frame(later), "the frame that shows the end");
        assert!(!slide.wants_frame(later), "then none");
    }

    #[test]
    fn a_change_of_space_slides_unless_it_was_announced() {
        let at = (Instant::now(), Motion::default());
        let projects = || DemoShell::rich().projects();
        for &(name, announced, to, slides) in CASES {
            let mut slide = SpaceSlide::default();
            slide.follow(Some("inv".into()), projects, at);
            assert!(slide.shown(at).is_none(), "{name}: the first sighting");
            announce(&mut slide, announced);
            slide.follow(Some(to.into()), projects, at);
            assert_eq!(slide.shown(at).is_some(), slides, "{name}");
        }
    }
}
